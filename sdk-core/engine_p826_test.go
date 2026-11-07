//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestListenerExitClosesEstablishedLocalConnP826(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	port1 := mustFreeTCPPortOn(t, "127.0.0.1")
	port2 := mustFreeTCPPortOn(t, "127.0.0.1")
	locals := distinctTunnelTestLocalPorts(t, 2, port1, port2)
	localA, localB := locals[0], locals[1]
	p1 := strconv.Itoa(port1)
	p2 := strconv.Itoa(port2)
	tlsListenerPort1, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", p1), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen TLS on first node port: %v", err)
	}
	go func() {
		for {
			c, err := tlsListenerPort1.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	plainListenerPort2, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", p2))
	if err != nil {
		t.Fatalf("plain listen on second node port: %v", err)
	}
	t.Cleanup(func() { _ = plainListenerPort2.Close() })
	go func() {
		for {
			c, err := plainListenerPort2.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
			}(c)
		}
	}()

	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localA, "nodePort": port1},
			{"id": "b", "localPort": localB, "nodePort": port2},
		},
		"accessPoints": []map[string]string{
			tunnelAccessPointRow(t, nodeCert),
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal bootstrap: %v", err)
	}

	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("stub listen: %v", err)
	}
	t.Cleanup(func() { _ = stubLn.Close() })
	stubAddr := stubLn.Addr().String()
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(bootstrapBody)
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	setBootstrapRoundTripperForTest(&http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	})
	setSessionURLForTest("https://shield.example/v1/session")

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	connReady := make(chan struct{})
	var localConn net.Conn
	go func() {
		localConn = dialLoopbackTLS(t, localB)
		close(connReady)
	}()
	<-connReady
	waitForActiveRelayConns(t, 1, 3*time.Second)

	mu.Lock()
	if len(listeners) < 2 {
		mu.Unlock()
		t.Fatal("want two listeners")
	}
	_ = listeners[0].Close()
	mu.Unlock()

	_ = localConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 64)
	_, readErr := localConn.Read(buf)
	_ = localConn.Close()

	t.Run("readEndsAfterPeerListenerClosed", func(t *testing.T) {
		if readErr == nil {
			t.Fatal("expected read to end after listener shutdown")
		}
	})
	waitForActiveRelayConns(t, 0, 3*time.Second)
}
