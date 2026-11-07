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

func TestRelayUsesRefreshedServerCARootsP836(t *testing.T) {
	resetEngineGlobals(t)

	oldCACert, oldCAKey, oldCAPEM := mustTunnelCA(t)
	newCACert, newCAKey, newCAPEM := mustTunnelCA(t)
	nodeCertOld := mustTunnelServerCert(t, oldCACert, oldCAKey, "node-a.example")
	nodeCertNew := mustTunnelServerCert(t, newCACert, newCAKey, "node-a.example")
	initClientCert, initClientPEM, initClientKeyPEM := mustTunnelClientCertSerial(t, oldCACert, oldCAKey, 3)
	rootsPool := x509.NewCertPool()
	if !rootsPool.AppendCertsFromPEM(oldCAPEM) {
		t.Fatal("old ca pool")
	}

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	localPort := tunnelTestLocalPort(t, nodePort)
	const dialAddr = "203.0.113.10"

	tlsProbe, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCertOld}})
	if err != nil {
		t.Fatalf("probe listen: %v", err)
	}
	go acceptDiscardTLS(tlsProbe)

	initBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-a.example",
				"dialAddr":   dialAddr,
				"region":     "r",
				"spkiSha256": spkiSHA256HexFromTLSCert(t, nodeCertOld),
			},
		},
		"clientCertPem": string(initClientPEM),
		"clientKeyPem":  string(initClientKeyPEM),
		"serverCaPem":   string(oldCAPEM),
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
				"host":       "node-a.example",
				"dialAddr":   dialAddr,
				"region":     "r",
				"spkiSha256": spkiSHA256HexFromTLSCert(t, nodeCertNew),
			},
		},
		"clientCertPem": string(initClientPEM),
		"clientKeyPem":  string(initClientKeyPEM),
		"serverCaPem":   string(newCAPEM),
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
		if addr != nodeDialAddress(dialAddr, nodePort) {
			return nil, context.Canceled
		}
		clientCert := initClientCert
		roots := rootsPool
		if snap := tunnelSnap; snap != nil && snap.serverRoots != nil {
			clientCert = snap.clientCert
			roots = snap.serverRoots
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)))
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      roots,
			ServerName:   "node-a.example",
			// Mirror production verify path for refreshed roots.
			InsecureSkipVerify: true,
			VerifyConnection: func(cs tls.ConnectionState) error {
				if len(cs.PeerCertificates) == 0 {
					return context.Canceled
				}
				return verifyNodeLeaf(cs.PeerCertificates[0], "node-a.example", roots, cs.PeerCertificates)
			},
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

	_ = tlsProbe.Close()
	releaseTCPListenPort(t, nodePort)

	var oldPing, newPing atomic.Bool
	oldLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCertOld}})
	if err != nil {
		t.Fatalf("old stub listen: %v", err)
	}
	startRelayPingLogger(oldLn, &oldPing)

	bootstrapListAt = time.Now().Add(-31 * time.Second)

	conn1 := dialLoopbackTLS(t, localPort)
	if _, err := conn1.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = conn1.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, readErr := conn1.Read(make([]byte, 64))
	_ = conn1.Close()

	t.Run("oldCAStubNoPing", func(t *testing.T) {
		if oldPing.Load() {
			t.Fatal("old CA stub received ping after refresh switched serverCaPem")
		}
		if readErr == nil {
			t.Fatal("expected relay failure with old CA node cert under refreshed roots")
		}
	})

	_ = oldLn.Close()
	releaseTCPListenPort(t, nodePort)
	clearDialAddrCooldowns()
	newLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCertNew}})
	if err != nil {
		t.Fatalf("new stub listen: %v", err)
	}
	t.Cleanup(func() { _ = newLn.Close() })
	startRelayPingLogger(newLn, &newPing)

	conn2 := dialLoopbackTLS(t, localPort)
	if _, err := conn2.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	rd := bufio.NewReader(conn2)
	if line, err := rd.ReadString('\n'); err != nil || strings.TrimSpace(line) != "pong" {
		t.Fatalf("read pong: %v line=%q", err, line)
	}
	_ = conn2.Close()
	testwait.PollUntil(t, 3*time.Second, "new CA stub ping", func() bool { return newPing.Load() })

	t.Run("newCAStubPing", func(t *testing.T) {
		if !newPing.Load() {
			t.Fatal("new CA stub did not receive ping")
		}
		if oldPing.Load() {
			t.Fatal("old CA stub must stay silent after swap")
		}
	})
}

func acceptDiscardTLS(ln net.Listener) {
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

func startRelayPingLogger(ln net.Listener, sawPing *atomic.Bool) {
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
					sawPing.Store(true)
				}
				_, _ = client.Write([]byte("pong\n"))
			}(c)
		}
	}()
}
