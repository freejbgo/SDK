//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIPv6DialAddrRelayPingPongP808(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-v6.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var stubPing atomic.Bool
	nodePort := mustFreeTCPPortOn(t, "::1")
	localPort := tunnelTestLocalPort(t)
	ln, err := tls.Listen("tcp", net.JoinHostPort("::1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen ::1: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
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

	wantDial := nodeDialAddress("2001:db8::1", nodePort)
	loopbackDial := net.JoinHostPort("::1", strconv.Itoa(nodePort))
	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != wantDial {
			return nil, context.Canceled
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, loopbackDial)
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      pool,
			ServerName:   "node-v6.example",
		})
		if err := conn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return conn, nil
	}
	t.Cleanup(func() { tunnelDialContext = nil })

	spki := spkiSHA256HexFromTLSCert(t, nodeCert)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-v6.example",
				"dialAddr":   "2001:db8::1",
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

	time.Sleep(30 * time.Millisecond)

	t.Run("stubLogsPing", func(t *testing.T) {
		stubPing.Store(false)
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
			t.Fatalf("local got %q, want pong", resp)
		}
		_ = local.Close()
		time.Sleep(20 * time.Millisecond)
		if !stubPing.Load() {
			t.Fatal("IPv6 dial stub did not log ping")
		}
	})

	t.Run("localReceivesPong", func(t *testing.T) {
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
		_ = local.Close()
	})
}
