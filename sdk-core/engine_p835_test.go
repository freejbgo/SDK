//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"shield/testwait"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func mustTunnelClientCertSerial(t *testing.T, ca *x509.Certificate, caKey *rsa.PrivateKey, serial int64) (tls.Certificate, []byte, []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(serial),
		Subject:               pkix.Name{CommonName: "sdk-client"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	pk8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk8})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	return cert, certPEM, keyPEM
}

func TestRelayPresentsRefreshedClientCertP835(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	initClientCert, initClientPEM, initClientKeyPEM := mustTunnelClientCertSerial(t, caCert, caKey, 3)
	_, refreshClientPEM, refreshClientKeyPEM := mustTunnelClientCertSerial(t, caCert, caKey, 4)
	rootsPool := mustTunnelPool(t, serverCAPEM)

	refreshDER, _ := pem.Decode(refreshClientPEM)
	if refreshDER == nil {
		t.Fatal("decode refresh client pem")
	}

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	localPort := tunnelTestLocalPort(t, nodePort)
	const dialAddr = "203.0.113.10"

	tlsProbe, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("probe listen: %v", err)
	}
	go func() {
		for {
			c, err := tlsProbe.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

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
				"spkiSha256": spkiSHA256HexFromTLSCert(t, nodeCert),
			},
		},
		"clientCertPem": string(initClientPEM),
		"clientKeyPem":  string(initClientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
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
				"spkiSha256": spkiSHA256HexFromTLSCert(t, nodeCert),
			},
		},
		"clientCertPem": string(refreshClientPEM),
		"clientKeyPem":  string(refreshClientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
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

	var presentedClientDER atomic.Value

	setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != nodeDialAddress(dialAddr, nodePort) {
			return nil, context.Canceled
		}
		clientCert := initClientCert
		roots := rootsPool
		if snap := tunnelSnap; snap != nil && len(snap.clientCert.Certificate) > 0 {
			clientCert = snap.clientCert
			roots = snap.serverRoots
		}
		if bootstrapPOSTs.Load() > 1 && len(clientCert.Certificate) > 0 {
			presentedClientDER.Store(append([]byte(nil), clientCert.Certificate[0]...))
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)))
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
	})
	t.Cleanup(func() { tunnelDialContext = nil })

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	_ = tlsProbe.Close()
	releaseTCPListenPort(t, nodePort)

	relayLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{
		Certificates: []tls.Certificate{nodeCert},
	})
	if err != nil {
		t.Fatalf("relay listen: %v", err)
	}
	t.Cleanup(func() { _ = relayLn.Close() })
	go func() {
		for {
			c, err := relayLn.Accept()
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
					_, _ = client.Write([]byte("pong\n"))
				}
			}(c)
		}
	}()

	bootstrapListAt = time.Now().Add(-31 * time.Second)

	conn := dialLoopbackTLS(t, localPort)
	if _, err := conn.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, _ = conn.Read(make([]byte, 64))
	_ = conn.Close()
	testwait.PollUntil(t, 3*time.Second, "relay presented client cert", func() bool {
		gotDER, ok := presentedClientDER.Load().([]byte)
		return ok && len(gotDER) > 0
	})

	gotDER, ok := presentedClientDER.Load().([]byte)
	if !ok || len(gotDER) == 0 {
		t.Fatal("relay dial did not present a client certificate after refresh")
	}
	if string(gotDER) != string(refreshDER.Bytes) {
		t.Fatalf("client cert DER on relay != refreshed clientCertPem bytes")
	}
}
