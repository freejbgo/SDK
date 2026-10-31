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
		go serveGostAPI()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
}

var apiMutations atomic.Int64

func serveGostAPI() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodDelete:
			n := apiMutations.Add(1)
			if path := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_COUNT_FILE")); path != "" {
				_ = os.WriteFile(path, []byte(strconv.FormatInt(n, 10)), 0o644)
			}
		}
		w.WriteHeader(http.StatusOK)
	})
	_ = http.ListenAndServe("127.0.0.1:18080", mux)
}
