package heartbeat_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
	"shield/testwait"
)

func TestPostRejectsUntrustedShieldExampleP624(t *testing.T) {
	received := make(chan struct{}, 1)
	cert, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case received <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	})

	ln, err := tlsListenShieldExample(t, cert)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	stubSrv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() { _ = stubSrv.Serve(ln) }()

	stubAddr := ln.Addr().String()
	heartbeat.SetDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{}
		return d.DialContext(ctx, network, stubAddr)
	})
	t.Cleanup(func() { heartbeat.SetDialContextForTest(nil) })

	body, err := heartbeat.FirstBody()
	if err != nil {
		t.Fatalf("body: %v", err)
	}
	_, _, err = heartbeat.Post(context.Background(), "https://shield.example/v1/node/heartbeat", nodesecret.ValidTestSecret(), body)
	if err == nil {
		t.Fatal("expected TLS verification error")
	}

	testwait.WaitSignalOrAfter(t, received, 200*time.Millisecond, func() {
		t.Fatal("stub received heartbeat with untrusted certificate")
	}, nil)
}
