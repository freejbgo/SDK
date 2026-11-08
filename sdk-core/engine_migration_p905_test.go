//go:build !devhttp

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

func initAutoChangeTunnelP905(t *testing.T, conflictPort int, bootstrapBody []byte) (localPort int) {
	t.Helper()

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	const dialAddr = "203.0.113.10"

	nodeLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("node listen: %v", err)
	}
	go func() {
		for {
			c, err := nodeLn.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()
	t.Cleanup(func() { _ = nodeLn.Close() })

	if bootstrapBody == nil {
		var err2 error
		bootstrapBody, err2 = json.Marshal(map[string]any{
			"code": 150,
			"rules": []map[string]any{
				{"id": "a", "localPort": conflictPort, "nodePort": nodePort},
			},
			"accessPoints": []map[string]string{
				{
					"host":       "node-a.example",
					"dialAddr":   dialAddr,
					"region":     "r",
					"spkiSha256": spkiSHA256HexFromTLSCert(t, nodeCert),
				},
			},
			"clientCertPem": string(clientCertPEM),
			"clientKeyPem":  string(clientKeyPEM),
			"serverCaPem":   string(serverCAPEM),
		})
		if err2 != nil {
			t.Fatalf("marshal: %v", err2)
		}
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

	bootstrapPool := x509.NewCertPool()
	if !bootstrapPool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	setBootstrapRoundTripperForTest(&http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: bootstrapPool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	})
	SetSessionURLForTest(t, "https://shield.example/v1/session")

	setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != nodeDialAddress(dialAddr, nodePort) {
			return nil, context.Canceled
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)))
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      pool,
			ServerName:   "node-a.example",
		})
		if err := conn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return conn, nil
	})
	t.Cleanup(clearTunnelDialContextForTest)

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init=%d want 150", got)
	}
	return LocalPort(0)
}

func TestRebindClosesEstablishedLocalConnP905(t *testing.T) {
	resetEngineGlobals(t)
	SetAutoChangeLocalPort(true)
	t.Cleanup(func() { SetAutoChangeLocalPort(false) })

	conflictPort := mustFreeTCPPortOn(t, "127.0.0.1")
	hold, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(conflictPort)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hold.Close() })

	port1 := initAutoChangeTunnelP905(t, conflictPort, nil)
	conn1 := dialLoopbackTLS(t, port1)
	// Detach cleanup so we observe close from rebind instead of test end.
	t.Cleanup(func() {})

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("second Init=%d want 150", got)
	}
	port2 := ResolveListenPort("127.0.0.1", conflictPort)
	if port2 == port1 {
		t.Fatalf("expected new listen port after rebind, still %d", port1)
	}

	buf := make([]byte, 1)
	_ = conn1.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if _, err := conn1.Read(buf); err == nil {
		t.Fatal("conn1 still readable after rebind")
	}

	conn2 := dialLoopbackTLS(t, port2)
	if port2 != LocalPort(0) {
		t.Fatalf("LocalPort=%d ResolveListenPort=%d", LocalPort(0), port2)
	}
	_ = conn2.Close()
	t.Cleanup(func() { Stop() })
}
