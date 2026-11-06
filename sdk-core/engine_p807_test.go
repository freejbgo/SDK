//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
)

func TestIPv6NodeDialUsesJoinHostPortP807(t *testing.T) {
	t.Run("formats2001db8", func(t *testing.T) {
		got := nodeDialAddress("2001:db8::1", 20001)
		want := net.JoinHostPort("2001:db8::1", "20001")
		if got != want {
			t.Fatalf("nodeDialAddress = %q, want %q", got, want)
		}
	})

	t.Run("stubReceivesConnection", func(t *testing.T) {
		resetEngineGlobals(t)

		caCert, caKey, serverCAPEM := mustTunnelCA(t)
		nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-v6.example")
		_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

		nodePort := mustFreeTCPPortOn(t, "::1")
		localPort := tunnelTestLocalPort(t)
		ln, err := tls.Listen("tcp", net.JoinHostPort("::1", strconv.Itoa(nodePort)), &tls.Config{
			Certificates: []tls.Certificate{nodeCert},
		})
		if err != nil {
			t.Fatalf("listen ::1: %v", err)
		}
		t.Cleanup(func() { _ = ln.Close() })

		var accepted atomic.Bool
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				accepted.Store(true)
				go func(client net.Conn) {
					_, _ = io.Copy(io.Discard, client)
					_ = client.Close()
				}(c)
			}
		}()

		spki := spkiSHA256HexFromTLSCert(t, nodeCert)
		body, err := json.Marshal(map[string]any{
			"code": 150,
			"rules": []map[string]any{
				{"id": "a", "localPort": localPort, "nodePort": nodePort},
			},
			"accessPoints": []map[string]string{
				{
					"host":       "node-v6.example",
					"dialAddr":   "::1",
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
		if !accepted.Load() {
			t.Fatal("IPv6 node stub did not accept connection")
		}
	})
}
