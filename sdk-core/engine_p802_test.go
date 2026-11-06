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

func startPingOrigin(t *testing.T, seen *atomic.Bool) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("origin listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				rd := bufio.NewReader(conn)
				line, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimSpace(line) == "ping" {
					seen.Store(true)
				}
				_, _ = conn.Write([]byte("pong\n"))
			}(c)
		}
	}()
	return ln.Addr().String()
}

func startRelayNode(t *testing.T, listenHost string, port int, cert tls.Certificate, originAddr string, handshakeDelay time.Duration) {
	t.Helper()
	ln, err := net.Listen("tcp", net.JoinHostPort(listenHost, strconv.Itoa(port)))
	if err != nil {
		t.Fatalf("listen %s:%d: %v", listenHost, port, err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			raw, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				if handshakeDelay > 0 {
					time.Sleep(handshakeDelay)
				}
				srv := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}})
				if err := srv.Handshake(); err != nil {
					_ = c.Close()
					return
				}
				up, err := net.Dial("tcp", originAddr)
				if err != nil {
					_ = srv.Close()
					return
				}
				done := make(chan struct{}, 2)
				go func() {
					_, _ = io.Copy(up, srv)
					done <- struct{}{}
				}()
				go func() {
					_, _ = io.Copy(srv, up)
					done <- struct{}{}
				}()
				<-done
				<-done
				_ = srv.Close()
				_ = up.Close()
			}(raw)
		}
	}()
}

func TestInitPrefersFasterAccessPointP802(t *testing.T) {
	fastBind, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skipf("127.0.0.2 not available: %v", err)
	}
	_ = fastBind.Close()

	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	slowCert := mustTunnelServerCert(t, caCert, caKey, "slow.example")
	fastCert := mustTunnelServerCert(t, caCert, caKey, "fast.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	var slowPing, fastPing atomic.Bool
	slowOrigin := startPingOrigin(t, &slowPing)
	fastOrigin := startPingOrigin(t, &fastPing)

	relayPort := mustSharedListenPort(t, "127.0.0.1", "127.0.0.2")

	startRelayNode(t, "127.0.0.1", relayPort, slowCert, slowOrigin, 500*time.Millisecond)
	startRelayNode(t, "127.0.0.2", relayPort, fastCert, fastOrigin, 0)

	spkiSlow := spkiSHA256HexFromTLSCert(t, slowCert)
	spkiFast := spkiSHA256HexFromTLSCert(t, fastCert)
	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": relayPort},
		},
		"accessPoints": []map[string]string{
			{"host": "slow.example", "dialAddr": "127.0.0.1", "region": "s", "spkiSha256": spkiSlow},
			{"host": "fast.example", "dialAddr": "127.0.0.2", "region": "f", "spkiSha256": spkiFast},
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
	if tunnelSnap == nil || tunnelSnap.accessPoint.Host != "fast.example" {
		host := ""
		if tunnelSnap != nil {
			host = tunnelSnap.accessPoint.Host
		}
		t.Fatalf("selected host = %q, want fast.example", host)
	}

	time.Sleep(30 * time.Millisecond)
	local := dialLoopbackTLS(t, localPort)
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	rd := bufio.NewReader(local)
	resp, err := rd.ReadString('\n')
	if err != nil {
		t.Fatalf("read pong: %v", err)
	}
	if strings.TrimSpace(resp) != "pong" {
		t.Fatalf("got %q, want pong", resp)
	}
	time.Sleep(50 * time.Millisecond)
	if !fastPing.Load() {
		t.Fatal("fast node origin did not receive ping")
	}
	if slowPing.Load() {
		t.Fatal("slow node origin received ping")
	}
}
