//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"shield/testwait"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func startDelayedTLSRelayNode(t *testing.T, listenAddr string, cert tls.Certificate, originAddr string, tcpAccepted *atomic.Bool) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		t.Fatalf("listen %s: %v", listenAddr, err)
	}
	go func() {
		for {
			raw, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				tcpAccepted.Store(true)
				buf := make([]byte, 4096)
				for {
					_, err := c.Read(buf)
					if err != nil {
						break
					}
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
	return ln
}

func TestRelayTimeoutDoesNotRetainBytesP820(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	localPort := tunnelTestLocalPort(t)

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	tlsLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("tls listen: %v", err)
	}
	go func() {
		for {
			c, err := tlsLn.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			tunnelAccessPointRow(t, nodeCert),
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

	_ = tlsLn.Close()
	releaseTCPListenPort(t, nodePort)

	var originPing, nodeTCP atomic.Bool
	originAddr := startPingOrigin(t, &originPing)
	delayLn := startDelayedTLSRelayNode(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), nodeCert, originAddr, &nodeTCP)
	t.Cleanup(func() { _ = delayLn.Close() })

	local := dialLoopbackTLS(t, localPort)
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	_ = local.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, _ = local.Read(make([]byte, 64))
	testwait.PollUntil(t, 2*time.Second, "node relay TCP accept", func() bool {
		return nodeTCP.Load()
	})

	t.Run("nodeAcceptedTCP", func(t *testing.T) {
		if !nodeTCP.Load() {
			t.Fatal("node stub never accepted relay TCP")
		}
	})
	t.Run("originNoPing", func(t *testing.T) {
		if originPing.Load() {
			t.Fatal("origin received ping after relay timed out")
		}
	})
}
