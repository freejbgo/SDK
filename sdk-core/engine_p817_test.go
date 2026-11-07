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
	"shield/testwait"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func startRelayNodeCloseable(t *testing.T, listenHost string, port int, cert tls.Certificate, originAddr string) net.Listener {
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
	return ln
}

func TestRelayFailsOverToNextCandidateP817(t *testing.T) {
	fastBind, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skipf("127.0.0.2 not available: %v", err)
	}
	_ = fastBind.Close()

	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	primaryCert := mustTunnelServerCert(t, caCert, caKey, "primary.example")
	backupCert := mustTunnelServerCert(t, caCert, caKey, "backup.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	var primaryPing, backupPing atomic.Bool
	primaryOrigin := startPingOrigin(t, &primaryPing)
	backupOrigin := startPingOrigin(t, &backupPing)

	relayPort := mustSharedListenPort(t, "127.0.0.1", "127.0.0.2")

	primaryLn := startRelayNodeCloseable(t, "127.0.0.1", relayPort, primaryCert, primaryOrigin)
	startRelayNodeCloseable(t, "127.0.0.2", relayPort, backupCert, backupOrigin)

	spkiPrimary := spkiSHA256HexFromTLSCert(t, primaryCert)
	spkiBackup := spkiSHA256HexFromTLSCert(t, backupCert)
	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": relayPort},
		},
		"accessPoints": []map[string]string{
			{"host": "primary.example", "dialAddr": "127.0.0.1", "region": "p", "spkiSha256": spkiPrimary},
			{"host": "backup.example", "dialAddr": "127.0.0.2", "region": "b", "spkiSha256": spkiBackup},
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
	if tunnelSnap == nil || len(tunnelSnap.candidates) != 2 {
		t.Fatalf("candidate count = %d, want 2", len(tunnelSnap.candidates))
	}

	_ = primaryLn.Close()
	releaseTCPListenPort(t, relayPort)

	local := dialLoopbackTLS(t, localPort)
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	rd := bufio.NewReader(local)
	resp, err := rd.ReadString('\n')
	if err != nil {
		t.Fatalf("read pong: %v", err)
	}
	testwait.PollUntil(t, 3*time.Second, "backup origin received ping", func() bool {
		return backupPing.Load()
	})

	t.Run("pongFromBackup", func(t *testing.T) {
		if strings.TrimSpace(resp) != "pong" {
			t.Fatalf("got %q, want pong", resp)
		}
	})
	t.Run("pingOnBackupStub", func(t *testing.T) {
		if !backupPing.Load() {
			t.Fatal("backup node origin did not receive ping")
		}
		if primaryPing.Load() {
			t.Fatal("primary node origin received ping after primary stub closed")
		}
	})
}
