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
	"sync/atomic"
	"testing"
	"time"

	"shield/testwait"
)

func TestResolveUDPListenPortIdleP904(t *testing.T) {
	if got := ResolveUDPListenPort("127.0.0.1", 20000); got != 0 {
		t.Fatalf("idle want 0 got %d", got)
	}
}

func TestUdpForwardRoundTripP904(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	localPort := tunnelTestLocalPort(t)
	localUdpPort := mustFreeTCPPortOn(t, "127.0.0.1")
	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	nodeUdpPort := mustFreeTCPPortOn(t, "127.0.0.1")
	const dialAddr = "203.0.113.10"

	var nodeDatagrams atomic.Int32

	tcpNodeLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("tcp node: %v", err)
	}
	go func() {
		for {
			c, err := tcpNodeLn.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()
	t.Cleanup(func() { _ = tcpNodeLn.Close() })

	udpNodeLn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: nodeUdpPort})
	if err != nil {
		t.Fatalf("udp node: %v", err)
	}
	go func() {
		buf := make([]byte, 2048)
		for {
			n, from, err := udpNodeLn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			nodeDatagrams.Add(1)
			_, _ = udpNodeLn.WriteToUDP(buf[:n], from)
		}
	}()
	t.Cleanup(func() { _ = udpNodeLn.Close() })

	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{
				"id":           "a",
				"localPort":    localPort,
				"nodePort":     nodePort,
				"localUdpPort": localUdpPort,
				"nodeUdpPort":  nodeUdpPort,
			},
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
		t.Fatalf("stub: %v", err)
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
	setTunnelUdpDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != nodeDialAddress(dialAddr, nodeUdpPort) {
			return nil, context.Canceled
		}
		return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodeUdpPort)))
	})
	t.Cleanup(func() {
		clearTunnelDialContextForTest()
		clearTunnelUdpDialContextForTest()
	})

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init=%d want 150", got)
	}
	t.Cleanup(func() {
		Stop()
		releaseTCPListenPort(t, localPort)
		releaseTCPListenPort(t, localUdpPort)
	})

	if got := ResolveUDPListenPort("127.0.0.1", localUdpPort); got != localUdpPort {
		t.Fatalf("ResolveUDPListenPort=%d want %d", got, localUdpPort)
	}

	game, err := net.DialUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: localUdpPort})
	if err != nil {
		t.Fatalf("dial udp: %v", err)
	}
	t.Cleanup(func() { _ = game.Close() })
	msg := []byte("udp-probe-p904")
	if _, err := game.Write(msg); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = game.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 64)
	n, err := game.Read(buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(buf[:n]) != string(msg) {
		t.Fatalf("echo=%q want %q", buf[:n], msg)
	}
	testwait.PollUntil(t, 2*time.Second, "node udp received", func() bool {
		return nodeDatagrams.Load() >= 1
	})
}
