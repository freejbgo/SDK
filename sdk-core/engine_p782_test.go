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
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestEngineT2SingleRuleRelayP782(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	parsedCert, parsedPool, ok := parseBootstrapSession(string(clientCertPEM), string(clientKeyPEM), string(serverCAPEM))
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
				rd := bufio.NewReader(conn)
				line, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimSpace(line) != "ping" {
					return
				}
				_, _ = conn.Write([]byte("pong\n"))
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

	d := net.Dialer{Timeout: 2 * time.Second}
	sanity, err := tls.DialWithDialer(&d, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{
		Certificates: []tls.Certificate{parsedCert},
		RootCAs:      parsedPool,
		ServerName:   "node-a.example",
	})
	if err != nil {
		t.Fatalf("sanity tls dial: %v", err)
	}
	_, _ = sanity.Write([]byte("ping\n"))
	_ = sanity.Close()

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

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}
	if tunnelSnap == nil {
		t.Fatal("tunnelSnap nil after Init with PEM bootstrap")
	}
	if tunnelSnap.accessPoint.DialAddr != "127.0.0.1" {
		t.Fatalf("DialAddr = %q, want 127.0.0.1", tunnelSnap.accessPoint.DialAddr)
	}

	time.Sleep(30 * time.Millisecond)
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
	if strings.Contains(originLn.Addr().String(), "7000") {
		t.Fatal("unexpected origin port in fixture")
	}
}
