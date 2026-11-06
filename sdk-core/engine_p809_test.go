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

func TestIPv6DialTwoRulesNodePortsP809(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-v6.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	portA := mustFreeTCPPortOn(t, "::1")
	portB := mustFreeTCPPortOn(t, "::1")
	var pingPortA, pingPortB atomic.Bool
	startNodePingLogger(t, net.JoinHostPort("::1", strconv.Itoa(portA)), nodeCert, &pingPortA)
	startNodePingLogger(t, net.JoinHostPort("::1", strconv.Itoa(portB)), nodeCert, &pingPortB)

	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		var loopback string
		switch addr {
		case nodeDialAddress("2001:db8::1", portA):
			loopback = net.JoinHostPort("::1", strconv.Itoa(portA))
		case nodeDialAddress("2001:db8::1", portB):
			loopback = net.JoinHostPort("::1", strconv.Itoa(portB))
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
	locals := distinctTunnelTestLocalPorts(t, 2)
	localA, localB := locals[0], locals[1]
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localA, "nodePort": portA},
			{"id": "b", "localPort": localB, "nodePort": portB},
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

	t.Run("localRuleAHitsNodePortAOnly", func(t *testing.T) {
		pingPortA.Store(false)
		pingPortB.Store(false)
		local := dialLoopbackTLS(t, localA)
		if _, err := local.Write([]byte("ping\n")); err != nil {
			t.Fatalf("write: %v", err)
		}
		rd := bufio.NewReader(local)
		if line, err := rd.ReadString('\n'); err != nil || strings.TrimSpace(line) != "pong" {
			t.Fatalf("read pong: %v line=%q", err, line)
		}
		_ = local.Close()
		time.Sleep(20 * time.Millisecond)
		if !pingPortA.Load() {
			t.Fatal("rule A node stub did not receive ping")
		}
		if pingPortB.Load() {
			t.Fatal("rule B node stub received ping when dialing local rule A")
		}
	})

	t.Run("localRuleBHitsNodePortBOnly", func(t *testing.T) {
		pingPortA.Store(false)
		pingPortB.Store(false)
		local := dialLoopbackTLS(t, localB)
		if _, err := local.Write([]byte("ping\n")); err != nil {
			t.Fatalf("write: %v", err)
		}
		rd := bufio.NewReader(local)
		if line, err := rd.ReadString('\n'); err != nil || strings.TrimSpace(line) != "pong" {
			t.Fatalf("read pong: %v line=%q", err, line)
		}
		_ = local.Close()
		time.Sleep(20 * time.Millisecond)
		if !pingPortB.Load() {
			t.Fatal("rule B node stub did not receive ping")
		}
		if pingPortA.Load() {
			t.Fatal("rule A node stub received ping when dialing local rule B")
		}
	})
}
