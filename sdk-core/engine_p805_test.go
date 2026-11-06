//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestInitProbesFourConcurrentBeforeFifthP805(t *testing.T) {
	if _, err := net.Listen("tcp", "127.0.0.2:0"); err != nil {
		t.Skipf("127.0.0.2 not available: %v", err)
	}
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	slowDNS := []string{"ap1.example", "ap2.example", "ap3.example", "ap4.example"}
	slowCert := mustTunnelServerCertDNS(t, caCert, caKey, "ap1.example", slowDNS)
	fastCert := mustTunnelServerCert(t, caCert, caKey, "ap5.example")

	sharedPort := mustSharedListenPort(t, "127.0.0.1", "127.0.0.2")
	portStr := strconv.Itoa(sharedPort)
	var slowAcceptCount atomic.Int32
	slowLn, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", portStr))
	if err != nil {
		t.Fatalf("slow listen: %v", err)
	}
	t.Cleanup(func() { _ = slowLn.Close() })
	go func() {
		for {
			raw, err := slowLn.Accept()
			if err != nil {
				return
			}
			slowAcceptCount.Add(1)
			go func(c net.Conn) {
				time.Sleep(30 * time.Second)
				srv := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{slowCert}})
				_ = srv.Handshake()
				_ = srv.Close()
			}(raw)
		}
	}()

	var fastDialStarted atomic.Bool
	nodeProbeTCPConnectedAddr = func(dialAddr string) {
		if dialAddr == "127.0.0.2" {
			fastDialStarted.Store(true)
		}
	}
	t.Cleanup(func() { nodeProbeTCPConnectedAddr = nil })

	var fastAccepted atomic.Bool
	fastLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.2", portStr), &tls.Config{Certificates: []tls.Certificate{fastCert}})
	if err != nil {
		t.Fatalf("fast listen: %v", err)
	}
	t.Cleanup(func() { _ = fastLn.Close() })
	go func() {
		for {
			c, err := fastLn.Accept()
			if err != nil {
				return
			}
			fastAccepted.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	accessPoints := make([]map[string]string, 5)
	slowSPKI := spkiSHA256HexFromTLSCert(t, slowCert)
	for i := 0; i < 4; i++ {
		host := fmt.Sprintf("ap%d.example", i+1)
		accessPoints[i] = map[string]string{
			"host":       host,
			"dialAddr":   "127.0.0.1",
			"region":     "r",
			"spkiSha256": slowSPKI,
		}
	}
	accessPoints[4] = map[string]string{
		"host":       "ap5.example",
		"dialAddr":   "127.0.0.2",
		"region":     "r",
		"spkiSha256": spkiSHA256HexFromTLSCert(t, fastCert),
	}

	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": sharedPort},
		},
		"accessPoints":  accessPoints,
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

	var probeStart time.Time
	probeBatchStarted = func(t time.Time) { probeStart = t }
	t.Cleanup(func() { probeBatchStarted = nil })

	initStart := time.Now()
	done := make(chan int, 1)
	go func() { done <- Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91") }()

	deadline := time.Now().Add(2 * time.Second)
	for probeStart.IsZero() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if probeStart.IsZero() {
		t.Fatal("probes never started")
	}
	wait := time.Until(probeStart.Add(500 * time.Millisecond))
	if wait > 0 {
		time.Sleep(wait)
	}

	t.Run("fourSlowTCPOnlyAtHalfSecond", func(t *testing.T) {
		if got := slowAcceptCount.Load(); got != 4 {
			t.Fatalf("slow TCP accepts = %d, want 4 at 0.5s", got)
		}
		if n := atomic.LoadInt32(&probeInFlight); n < 4 {
			t.Fatalf("probe in flight = %d, want at least 4 at 0.5s", n)
		}
		if fastDialStarted.Load() {
			t.Fatal("fast access point probe dial started before 0.5s")
		}
		if fastAccepted.Load() {
			t.Fatal("fast access point already accepted at 0.5s")
		}
	})

	var got int
	select {
	case got = <-done:
	case <-time.After(4*time.Second - time.Since(initStart)):
		t.Fatal("Init did not return within 4s")
	}

	t.Run("init150", func(t *testing.T) {
		if got != 150 {
			t.Fatalf("Init = %d, want 150", got)
		}
		if tunnelSnap == nil || tunnelSnap.accessPoint.Host != "ap5.example" {
			host := ""
			if tunnelSnap != nil {
				host = tunnelSnap.accessPoint.Host
			}
			t.Fatalf("selected host = %q, want ap5.example", host)
		}
	})
}
