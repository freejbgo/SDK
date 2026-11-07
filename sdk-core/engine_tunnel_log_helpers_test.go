//go:build linux

package sdkcore

import (
	"bytes"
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
	"testing"
	"time"
)

func forwardPingPongT2Log(t *testing.T, logBuf *bytes.Buffer) []map[string]json.RawMessage {
	t.Helper()
	engineLogWriter = logBuf

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	clientCert, roots, ok := parseBootstrapSession(string(clientCertPEM), string(clientKeyPEM), string(serverCAPEM))
	if !ok {
		t.Fatal("parseBootstrapSession failed")
	}

	originLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("origin listen: %v", err)
	}
	t.Cleanup(func() { _ = originLn.Close() })
	go func() {
		for {
			c, err := originLn.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				buf := make([]byte, 64)
				n, _ := conn.Read(buf)
				if n > 0 {
					_, _ = conn.Write([]byte("pong\n"))
				}
			}(c)
		}
	}()

	nodeLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{nodeCert},
	})
	if err != nil {
		t.Fatalf("node listen: %v", err)
	}
	t.Cleanup(func() { _ = nodeLn.Close() })
	nodePort := tcpListenerPort(t, nodeLn)
	nodeDial := net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort))
	testHookMu.Lock()
	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		raw, err := (&net.Dialer{}).DialContext(ctx, network, nodeDial)
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      roots,
			ServerName:   "node-a.example",
		})
		if err := conn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return conn, nil
	}
	testHookMu.Unlock()
	t.Cleanup(func() {
		testHookMu.Lock()
		tunnelDialContext = nil
		testHookMu.Unlock()
	})
	go func() {
		for {
			c, err := nodeLn.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				up, err := net.Dial("tcp", originLn.Addr().String())
				if err != nil {
					_ = client.Close()
					return
				}
				done := make(chan struct{}, 2)
				go func() {
					_, _ = io.Copy(up, client)
					done <- struct{}{}
				}()
				go func() {
					_, _ = io.Copy(client, up)
					done <- struct{}{}
				}()
				<-done
				<-done
				_ = client.Close()
				_ = up.Close()
			}(c)
		}
	}()

	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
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
	go func() {
		stub := &http.Server{
			ReadHeaderTimeout: 10 * time.Second,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(bootstrapBody)
			}),
		}
		_ = stub.Serve(stubLn)
	}()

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

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}
	waitForProbeIdle(t, 5*time.Second)
	clearDialAddrCooldowns()

	local := dialLoopbackTLS(t, localPort)
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	var pongBuf [16]byte
	testwait.PollUntil(t, 30*time.Second, "pong on local forward", func() bool {
		_ = local.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		n, err := local.Read(pongBuf[:])
		_ = local.SetReadDeadline(time.Time{})
		if err != nil || n == 0 {
			return false
		}
		return strings.Contains(string(pongBuf[:n]), "pong")
	})
	testwait.PollUntil(t, 15*time.Second, "engine forward log", func() bool {
		return strings.Contains(logBuf.String(), `"msg":"forward"`)
	})
	return parseEngineLogLines(t, logBuf.String())
}
