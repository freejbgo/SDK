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
	"testing"
	"time"
)

func TestStateReturnsWhileRelayBlockedP783(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	nodeLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{nodeCert},
	})
	if err != nil {
		t.Fatalf("node listen: %v", err)
	}
	t.Cleanup(func() { _ = nodeLn.Close() })
	nodePort := tcpListenerPort(t, nodeLn)

	nodeConnected := make(chan struct{}, 4)
	go func() {
		var accepts int
		for {
			c, err := nodeLn.Accept()
			if err != nil {
				return
			}
			accepts++
			if accepts >= 2 {
				nodeConnected <- struct{}{}
			}
			n := accepts
			go func(client net.Conn) {
				if n < 2 {
					_, _ = io.Copy(io.Discard, client)
					_ = client.Close()
					return
				}
				select {}
			}(c)
		}
	}()

	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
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
	go func() {
		stub := &http.Server{
			ReadHeaderTimeout: 10 * time.Second,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(bootstrapBody)
			}),
		}
		_ = stub.Serve(stubLn)
	}()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	bootstrapRoundTripper = &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	}
	SessionURL = "https://shield.example/v1/session"

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	local := dialLoopbackTLS(t, localPort)
	t.Cleanup(func() { _ = local.Close() })
	go func() {
		payload := make([]byte, 256*1024)
		for i := range payload {
			payload[i] = 'x'
		}
		_, _ = local.Write(payload)
	}()

	select {
	case <-nodeConnected:
	case <-time.After(3 * time.Second):
		t.Fatal("node stub did not accept tunnel")
	}

	stateDone := make(chan int, 1)
	go func() {
		stateDone <- State()
	}()

	select {
	case got := <-stateDone:
		if got != 150 {
			t.Fatalf("State = %d, want 150", got)
		}
	case <-time.After(time.Second):
		t.Fatal("State did not return within 1s while relay blocked")
	}
}
