//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"shield/testwait"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestHostNotCooledWhenOtherDialAddrWorksP823(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)
	spki := spkiSHA256HexFromTLSCert(t, nodeCert)

	localPort := tunnelTestLocalPort(t)
	const host = "node.example"

	var pingV6 atomic.Bool

	sharedPort := mustSharedListenPort(t, "127.0.0.1", "::1")
	portStr := strconv.Itoa(sharedPort)
	tlsV4, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", portStr), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen v4: %v", err)
	}
	go func() {
		for {
			c, err := tlsV4.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	tlsV6, err := tls.Listen("tcp", net.JoinHostPort("::1", portStr), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen v6: %v", err)
	}
	go func() {
		for {
			c, err := tlsV6.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	v4Dial := nodeDialAddress("203.0.113.10", sharedPort)
	v6Dial := nodeDialAddress("2001:db8::1", sharedPort)
	setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		var loopback string
		switch addr {
		case v4Dial:
			loopback = net.JoinHostPort("127.0.0.1", portStr)
		case v6Dial:
			loopback = net.JoinHostPort("::1", portStr)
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
			ServerName:   host,
		})
		if err := conn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return conn, nil
	})
	t.Cleanup(func() { tunnelDialContext = nil })

	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": sharedPort},
		},
		"accessPoints": []map[string]string{
			{"host": host, "dialAddr": "203.0.113.10", "region": "r", "spkiSha256": spki},
			{"host": host, "dialAddr": "2001:db8::1", "region": "r", "spkiSha256": spki},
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

	_ = tlsV4.Close()
	_ = tlsV6.Close()
	releaseTCPListenPortDualStack(t, sharedPort)

	plainV4, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", portStr))
	if err != nil {
		t.Fatalf("plain v4: %v", err)
	}
	t.Cleanup(func() { _ = plainV4.Close() })
	go func() {
		for {
			c, err := plainV4.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
			}(c)
		}
	}()

	relayV6, err := tls.Listen("tcp", net.JoinHostPort("::1", portStr), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("relay v6: %v", err)
	}
	t.Cleanup(func() { _ = relayV6.Close() })
	go func() {
		for {
			c, err := relayV6.Accept()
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
					pingV6.Store(true)
				}
				_, _ = client.Write([]byte("pong\n"))
			}(c)
		}
	}()

	local := dialLoopbackTLS(t, localPort)
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	rd := bufio.NewReader(local)
	resp, err := rd.ReadString('\n')
	if err != nil {
		t.Fatalf("read pong: %v", err)
	}
	_ = local.Close()
	testwait.PollUntil(t, 3*time.Second, "IPv6 stub ping", func() bool { return pingV6.Load() })

	t.Run("pongFromIPv6DialAddr", func(t *testing.T) {
		if strings.TrimSpace(resp) != "pong" {
			t.Fatalf("got %q, want pong", resp)
		}
	})
	t.Run("pingLoggedOnIPv6Stub", func(t *testing.T) {
		if !pingV6.Load() {
			t.Fatal("2001:db8::1 stub did not receive ping after 203.0.113.10 failure")
		}
	})
}
