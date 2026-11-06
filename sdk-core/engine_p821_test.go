//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDialAddrCooldownSkipsOtherRulePortP821(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var pingPort2, acceptedPort2 atomic.Bool

	port1 := mustFreeTCPPortOn(t, "127.0.0.1")
	port2 := mustFreeTCPPortOn(t, "127.0.0.1")
	locals := distinctTunnelTestLocalPorts(t, 2, port1, port2)
	localA, localB := locals[0], locals[1]
	spki := spkiSHA256HexFromTLSCert(t, nodeCert)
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

	tlsListenerPort2, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", p2), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen TLS on second node port: %v", err)
	}
	t.Cleanup(func() { _ = tlsListenerPort2.Close() })
	go func() {
		for {
			c, err := tlsListenerPort2.Accept()
			if err != nil {
				return
			}
			acceptedPort2.Store(true)
			go func(client net.Conn) {
				defer client.Close()
				rd := bufio.NewReader(client)
				line, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimSpace(line) == "ping" {
					pingPort2.Store(true)
				}
				_, _ = client.Write([]byte("pong\n"))
			}(c)
		}
	}()

	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil || host != "203.0.113.10" {
			return nil, context.Canceled
		}
		loopback := net.JoinHostPort("127.0.0.1", port)
		raw, err := (&net.Dialer{}).DialContext(ctx, network, loopback)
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
	}
	t.Cleanup(func() { tunnelDialContext = nil })

	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localA, "nodePort": port1},
			{"id": "b", "localPort": localB, "nodePort": port2},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-a.example",
				"dialAddr":   "203.0.113.10",
				"region":     "r",
				"spkiSha256": spki,
			},
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	runBootstrapStub(t, body)

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	_ = tlsListenerPort1.Close()
	time.Sleep(50 * time.Millisecond)

	plainListenerPort1, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", p1))
	if err != nil {
		t.Fatalf("plain listen on first node port: %v", err)
	}
	t.Cleanup(func() { _ = plainListenerPort1.Close() })
	go func() {
		for {
			c, err := plainListenerPort1.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
			}(c)
		}
	}()

	connA := dialLoopbackTLS(t, localA)
	if _, err := connA.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write rule a: %v", err)
	}
	_ = connA.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, _ = connA.Read(make([]byte, 64))
	_ = connA.Close()
	time.Sleep(50 * time.Millisecond)

	pingPort2.Store(false)
	acceptedPort2.Store(false)

	connB := dialLoopbackTLS(t, localB)
	if _, err := connB.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write rule b: %v", err)
	}
	_ = connB.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, readErr := connB.Read(make([]byte, 64))
	_ = connB.Close()
	time.Sleep(50 * time.Millisecond)

	t.Run("noPongOnSecondRule", func(t *testing.T) {
		if readErr == nil {
			t.Fatal("expected local B connection to close without pong")
		}
	})
	t.Run("noPingOnSecondNodePort", func(t *testing.T) {
		if pingPort2.Load() {
			t.Fatal("second node stub received ping during dialAddr cooldown")
		}
		if acceptedPort2.Load() {
			t.Fatal("second node stub accepted TCP during dialAddr cooldown")
		}
	})
}
