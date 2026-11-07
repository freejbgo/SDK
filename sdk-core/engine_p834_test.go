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

func TestRelayUsesIPv6AfterRefreshDropsV4P834(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	nodeCertV6 := mustTunnelServerCert(t, caCert, caKey, "node-v6.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	localPort := tunnelTestLocalPort(t, nodePort)
	const dialV4 = "203.0.113.10"
	const dialV6 = "2001:db8::1"
	spkiV4 := spkiSHA256HexFromTLSCert(t, nodeCert)
	spkiV6 := spkiSHA256HexFromTLSCert(t, nodeCertV6)

	tlsProbeV4, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("probe v4 listen: %v", err)
	}
	tlsProbeV6, err := tls.Listen("tcp", net.JoinHostPort("::1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCertV6}})
	if err != nil {
		t.Fatalf("probe v6 listen: %v", err)
	}
	acceptDiscard := func(ln net.Listener) {
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go func(client net.Conn) {
					_, _ = io.Copy(io.Discard, client)
					_ = client.Close()
				}(c)
			}
		}()
	}
	acceptDiscard(tlsProbeV4)
	acceptDiscard(tlsProbeV6)

	initBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-a.example",
				"dialAddr":   dialV4,
				"region":     "r",
				"spkiSha256": spkiV4,
			},
			{
				"host":       "node-v6.example",
				"dialAddr":   dialV6,
				"region":     "r",
				"spkiSha256": spkiV6,
			},
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal init: %v", err)
	}
	refreshBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-v6.example",
				"dialAddr":   dialV6,
				"region":     "r",
				"spkiSha256": spkiV6,
			},
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal refresh: %v", err)
	}

	var bootstrapPOSTs atomic.Int32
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
			if r.Method == http.MethodPost {
				bootstrapPOSTs.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			if bootstrapPOSTs.Load() <= 1 {
				_, _ = w.Write(initBody)
				return
			}
			_, _ = w.Write(refreshBody)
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
		var loopback string
		var serverName string
		switch addr {
		case nodeDialAddress(dialV4, nodePort):
			loopback = net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort))
			serverName = "node-a.example"
		case nodeDialAddress(dialV6, nodePort):
			loopback = net.JoinHostPort("::1", strconv.Itoa(nodePort))
			serverName = "node-v6.example"
		default:
			return nil, context.Canceled
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, loopback)
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      pool,
			ServerName:   serverName,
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

	_ = tlsProbeV4.Close()
	_ = tlsProbeV6.Close()
	releaseTCPListenPortDualStack(t, nodePort)

	var pingV4, pingV6 atomic.Bool
	startNodePingLogger(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), nodeCert, &pingV4)
	startNodePingLogger(t, net.JoinHostPort("::1", strconv.Itoa(nodePort)), nodeCertV6, &pingV6)

	bootstrapListAt = time.Now().Add(-31 * time.Second)

	conn := dialLoopbackTLS(t, localPort)
	if _, err := conn.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	rd := bufio.NewReader(conn)
	if line, err := rd.ReadString('\n'); err != nil || strings.TrimSpace(line) != "pong" {
		t.Fatalf("read pong: %v line=%q", err, line)
	}
	_ = conn.Close()
	testwait.PollUntil(t, 3*time.Second, "v6 stub ping", func() bool { return pingV6.Load() })

	t.Run("pingOnV6Stub", func(t *testing.T) {
		if !pingV6.Load() {
			t.Fatal("2001:db8::1 stub did not receive ping after v4 AP removed")
		}
	})
	t.Run("noPingOnV4Stub", func(t *testing.T) {
		if pingV4.Load() {
			t.Fatal("203.0.113.10 stub received ping after refresh dropped that AP")
		}
	})
}
