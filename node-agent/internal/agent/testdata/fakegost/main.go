// Command fakegost is a test double for gost: listens on SHIELD_FAKE_GOST_PORT until killed.
package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
)

func main() {
	raw := strings.TrimSpace(os.Getenv("SHIELD_FAKE_GOST_PORT"))
	port, err := strconv.Atoi(raw)
	if err != nil || port <= 0 {
		os.Exit(1)
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		os.Exit(1)
	}
	defer ln.Close()

	if os.Getenv("SHIELD_FAKE_GOST_API") == "1" {
		apiReady := make(chan struct{})
		go func() {
			serveGostAPI(apiReady)
		}()
		<-apiReady
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
}

var apiMutations atomic.Int64

func serveGostAPI(ready chan struct{}) {
	mux := http.NewServeMux()
	mux.HandleFunc("/config/services", handleGostServices)
	mux.HandleFunc("/", handleGostAPIDefault)
	ln, err := net.Listen("tcp", "127.0.0.1:18080")
	if err != nil {
		close(ready)
		return
	}
	close(ready)
	_ = (&http.Server{Handler: mux}).Serve(ln)
}

func handleGostServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if os.Getenv("SHIELD_GOST_HANG_GET") == "1" {
		hj, ok := w.(http.Hijacker)
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		select {}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"services":[]}`))
}

func handleGostAPIDefault(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodDelete:
		n := apiMutations.Add(1)
		if path := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_COUNT_FILE")); path != "" {
			_ = os.WriteFile(path, []byte(strconv.FormatInt(n, 10)), 0o644)
		}
	}
	w.WriteHeader(http.StatusOK)
}
