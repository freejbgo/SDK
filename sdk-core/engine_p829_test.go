//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRefreshDoesNotBypassDialAddrCooldownP829(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	localPort := tunnelTestLocalPort(t, nodePort)
	const dialAddr = "203.0.113.10"

	var stubPing, stubAccepted atomic.Bool

	tlsProbe, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("probe listen: %v", err)
	}
	go func() {
		for {
			c, err := tlsProbe.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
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
	if err != nil {
		t.Fatalf("marshal: %v", err)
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
			_, _ = w.Write(body)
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
	setSessionURLForTest("https://shield.example/v1/session")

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
	t.Cleanup(func() { tunnelDialContext = nil })

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	_ = tlsProbe.Close()
	releaseTCPListenPort(t, nodePort)

	relayLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("relay listen: %v", err)
	}
	t.Cleanup(func() { _ = relayLn.Close() })
	go func() {
		for {
			c, err := relayLn.Accept()
			if err != nil {
				return
			}
			stubAccepted.Store(true)
			go func(client net.Conn) {
				defer client.Close()
				rd := bufio.NewReader(client)
				line, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimSpace(line) == "ping" {
					stubPing.Store(true)
				}
				_, _ = client.Write([]byte("pong\n"))
			}(c)
		}
	}()

	markDialAddrCooldown(dialAddr)
	bootstrapListAt = time.Now().Add(-31 * time.Second)

	conn := dialLoopbackTLS(t, localPort)
	if _, err := conn.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, readErr := conn.Read(make([]byte, 64))
	_ = conn.Close()

	t.Run("noPongWhileCooled", func(t *testing.T) {
		if readErr == nil {
			t.Fatal("expected no pong while dialAddr remains in cooldown after refresh")
		}
	})
	t.Run("noPingOnCooledStub", func(t *testing.T) {
		if stubPing.Load() {
			t.Fatal("node stub received ping despite dialAddr cooldown after refresh")
		}
		if stubAccepted.Load() {
			t.Fatal("node stub accepted TCP despite dialAddr cooldown after refresh")
		}
	})
}
