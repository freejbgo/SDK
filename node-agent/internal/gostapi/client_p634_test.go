package gostapi_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"shield/node-agent/internal/gostapi"
)

func TestGetServicesTimesOutWithin6SecondsWhenStubHangsP634(t *testing.T) {
	t.Setenv("GOST_API_PASSWORD", "0123456789abcdef0123456789abcdef")

	release := make(chan struct{})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/config/services", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("hijack unavailable")
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		<-release
	})
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	gostapi.SetServicesURLForTest("http://" + ln.Addr().String() + "/config/services")
	t.Cleanup(func() { gostapi.SetServicesURLForTest("") })

	start := time.Now()
	_, err = gostapi.GetServices(context.Background())
	elapsed := time.Since(start)
	close(release)

	if err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed >= 6*time.Second {
		t.Fatalf("GET took %v, want under 6s", elapsed)
	}
}
