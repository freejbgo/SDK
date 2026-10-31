// Command fakegost is a test double for gost: listens on SHIELD_FAKE_GOST_PORT until killed.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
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

type storedService struct {
	Raw     json.RawMessage
	Target  string
	Port    int
	stop    chan struct{}
	stopped sync.WaitGroup
}

var (
	servicesMu sync.Mutex
	services   = map[string]*storedService{}
)

func serveGostAPI(ready chan struct{}) {
	apiPort := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_PORT"))
	if apiPort == "" {
		apiPort = "18080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/config/", handleGostConfig)
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", apiPort))
	if err != nil {
		close(ready)
		return
	}
	close(ready)
	_ = (&http.Server{Handler: mux}).Serve(ln)
}

func handleGostConfig(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	switch {
	case path == "/config/services" && r.Method == http.MethodGet:
		if os.Getenv("SHIELD_GOST_HANG_GET") == "1" {
			hang(w)
			return
		}
		writeServiceList(w)
	case path == "/config/services" && r.Method == http.MethodPost:
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		countMutation()
		if err := addService(raw); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	case strings.HasPrefix(path, "/config/services/") && r.Method == http.MethodDelete:
		name := strings.TrimPrefix(path, "/config/services/")
		name, _ = urlPathUnescape(name)
		if name == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		countMutation()
		if !removeService(name) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func urlPathUnescape(s string) (string, error) {
	return strings.ReplaceAll(s, "%2F", "/"), nil
}

func hang(w http.ResponseWriter) {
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

func writeServiceList(w http.ResponseWriter) {
	servicesMu.Lock()
	list := make([]json.RawMessage, 0, len(services))
	for _, svc := range services {
		list = append(list, svc.Raw)
	}
	servicesMu.Unlock()
	out, _ := json.Marshal(map[string]any{
		"data": map[string]any{
			"list": list,
		},
	})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

func addService(raw []byte) error {
	var meta struct {
		Name string `json:"name"`
		Addr string `json:"addr"`
		Forwarder struct {
			Nodes []struct {
				Addr string `json:"addr"`
			} `json:"nodes"`
		} `json:"forwarder"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return err
	}
	if meta.Name == "" || meta.Addr == "" || len(meta.Forwarder.Nodes) == 0 {
		return fmt.Errorf("invalid service")
	}
	port, err := parseListenPort(meta.Addr)
	if err != nil {
		return err
	}
	target := meta.Forwarder.Nodes[0].Addr
	stop := make(chan struct{})
	svc := &storedService{
		Raw:    append(json.RawMessage(nil), raw...),
		Target: target,
		Port:   port,
		stop:   stop,
	}
	svc.stopped.Add(1)
	go forwardListen(port, target, stop, &svc.stopped)

	servicesMu.Lock()
	if old, ok := services[meta.Name]; ok {
		close(old.stop)
		old.stopped.Wait()
	}
	services[meta.Name] = svc
	servicesMu.Unlock()
	return nil
}

func removeService(name string) bool {
	servicesMu.Lock()
	svc, ok := services[name]
	if ok {
		delete(services, name)
	}
	servicesMu.Unlock()
	if !ok {
		return false
	}
	close(svc.stop)
	svc.stopped.Wait()
	return true
}

func parseListenPort(addr string) (int, error) {
	addr = strings.TrimSpace(addr)
	if !strings.HasPrefix(addr, ":") {
		return 0, fmt.Errorf("addr %q", addr)
	}
	port, err := strconv.Atoi(addr[1:])
	if err != nil || port <= 0 {
		return 0, fmt.Errorf("addr %q", addr)
	}
	return port, nil
}

func forwardListen(port int, target string, stop <-chan struct{}, done *sync.WaitGroup) {
	defer done.Done()
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return
	}
	defer ln.Close()
	go func() {
		<-stop
		ln.Close()
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go proxyConn(conn, target)
	}
}

func proxyConn(client net.Conn, target string) {
	defer client.Close()
	up, err := net.Dial("tcp", target)
	if err != nil {
		return
	}
	defer up.Close()
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(up, client)
		close(done)
	}()
	_, _ = io.Copy(client, up)
	<-done
}

func countMutation() {
	n := apiMutations.Add(1)
	if path := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_COUNT_FILE")); path != "" {
		_ = os.WriteFile(path, []byte(strconv.FormatInt(n, 10)), 0o644)
	}
}
