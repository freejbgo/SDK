//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"shield/testwait"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestListenerExitSetsState2AndStopsOthersP825(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	portA := mustFreeTCPPortOn(t, "127.0.0.1")
	portB := mustFreeTCPPortOn(t, "127.0.0.1")
	locals := distinctTunnelTestLocalPorts(t, 2, portA, portB)
	localA, localB := locals[0], locals[1]
	var pingA, pingB atomic.Bool
	startNodePingLogger(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(portA)), nodeCert, &pingA)
	startNodePingLogger(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(portB)), nodeCert, &pingB)

	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localA, "nodePort": portA},
			{"id": "b", "localPort": localB, "nodePort": portB},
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

	mu.Lock()
	if len(listeners) != 2 {
		mu.Unlock()
		t.Fatalf("listener count = %d, want 2", len(listeners))
	}
	otherPort := ruleLocalPorts[1]
	_ = listeners[0].Close()
	mu.Unlock()

	testwait.PollUntil(t, 2*time.Second, "State() == 2 after listener close", func() bool {
		return State() == 2
	})

	t.Run("stateIs2", func(t *testing.T) {
		if got := State(); got != 2 {
			t.Fatalf("State = %d, want 2", got)
		}
	})
	t.Run("otherListenerNoLongerAccepts", func(t *testing.T) {
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(otherPort))
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			t.Fatalf("still accepted TCP on port %d", otherPort)
		}
	})
}
