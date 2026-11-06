// Command fakegost is a test double for gost: listens on SHIELD_FAKE_GOST_PORT until killed.
package main

import (
	"crypto/tls"
	"crypto/x509"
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
	"time"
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
	Raw      json.RawMessage
	Target   string
	Port     int
	useTLS   bool
	certFile string
	keyFile  string
	caFile   string
	stop     chan struct{}
	stopped  sync.WaitGroup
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
	if seed := strings.TrimSpace(os.Getenv("SHIELD_FAKE_GOST_SEED")); seed != "" {
		var items []json.RawMessage
		if err := json.Unmarshal([]byte(seed), &items); err == nil {
			for _, item := range items {
				_ = addService(item)
			}
		}
	}
	_ = (&http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}).Serve(ln)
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
		countMethod("POST")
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
		if failName := strings.TrimSpace(os.Getenv("SHIELD_GOST_FAIL_DELETE_NAME")); failName != "" && name == failName {
			countMethod("DELETE")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		countMethod("DELETE")
		if !removeService(name) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	case path == "/config/services" && r.Method == http.MethodPut:
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		countMethod("PUT")
		if err := addService(raw); err != nil {
			w.WriteHeader(http.StatusBadRequest)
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
	if os.Getenv("SHIELD_FAKE_GOST_LIST_SERVICES") == "1" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"services":[]}`))
		return
	}
	servicesMu.Lock()
	list := make([]json.RawMessage, 0, len(services))
	for _, svc := range services {
		list = append(list, svc.Raw)
	}
	servicesMu.Unlock()
	var out []byte
	if os.Getenv("SHIELD_FAKE_GOST_LIST_TOP") == "1" {
		out, _ = json.Marshal(list)
	} else {
		out, _ = json.Marshal(map[string]any{
			"data": map[string]any{
				"list": list,
			},
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

func addService(raw []byte) error {
	var meta struct {
		Name     string `json:"name"`
		Addr     string `json:"addr"`
		Listener struct {
			TLS struct {
				CertFile string `json:"certFile"`
				KeyFile  string `json:"keyFile"`
				CAFile   string `json:"caFile"`
			} `json:"tls"`
		} `json:"listener"`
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
	certFile := strings.TrimSpace(meta.Listener.TLS.CertFile)
	keyFile := strings.TrimSpace(meta.Listener.TLS.KeyFile)
	caFile := strings.TrimSpace(meta.Listener.TLS.CAFile)
	useTLS := false
	if certFile != "" && keyFile != "" {
		if _, err := loadServerTLS(certFile, keyFile, caFile); err == nil {
			useTLS = true
		}
	}

	servicesMu.Lock()
	if old, ok := services[meta.Name]; ok {
		if old.Port == port {
			old.Raw = append(json.RawMessage(nil), raw...)
			old.Target = target
			old.useTLS = useTLS
			old.certFile = certFile
			old.keyFile = keyFile
			old.caFile = caFile
			servicesMu.Unlock()
			return nil
		}
		close(old.stop)
		old.stopped.Wait()
	}
	stop := make(chan struct{})
	svc := &storedService{
		Raw:      append(json.RawMessage(nil), raw...),
		Target:   target,
		Port:     port,
		useTLS:   useTLS,
		certFile: certFile,
		keyFile:  keyFile,
		caFile:   caFile,
		stop:     stop,
	}
	svc.stopped.Add(1)
	services[meta.Name] = svc
	servicesMu.Unlock()
	go forwardListen(port, stop, &svc.stopped, useTLS)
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

func forwardListen(port int, stop <-chan struct{}, done *sync.WaitGroup, useTLS bool) {
	defer done.Done()
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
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
		if useTLS {
			go handleTLSClient(conn, port)
		} else {
			go proxyConnForPort(conn, port)
		}
	}
}

func handleTLSClient(raw net.Conn, port int) {
	defer raw.Close()
	certFile, keyFile, caFile, ok := tlsMaterialForPort(port)
	if !ok {
		return
	}
	cfg, err := loadServerTLS(certFile, keyFile, caFile)
	if err != nil {
		return
	}
	tlsConn := tls.Server(raw, cfg)
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	target := remapDialTarget(lookupForwardTarget(port))
	if target == "" {
		return
	}
	up, err := net.Dial("tcp", target)
	if err != nil {
		return
	}
	defer up.Close()
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(up, tlsConn)
		close(done)
	}()
	_, _ = io.Copy(tlsConn, up)
	<-done
}

func tlsMaterialForPort(port int) (certFile, keyFile, caFile string, ok bool) {
	servicesMu.Lock()
	defer servicesMu.Unlock()
	for _, svc := range services {
		if svc.Port == port && svc.useTLS {
			return svc.certFile, svc.keyFile, svc.caFile, true
		}
	}
	return "", "", "", false
}

func loadServerTLS(certFile, keyFile, caFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}
	if caFile != "" {
		caPEM, err := os.ReadFile(caFile)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("invalid client CA")
		}
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
		cfg.ClientCAs = pool
	}
	return cfg, nil
}

func lookupForwardTarget(port int) string {
	servicesMu.Lock()
	defer servicesMu.Unlock()
	for _, svc := range services {
		if svc.Port == port {
			return svc.Target
		}
	}
	return ""
}

func proxyConnForPort(client net.Conn, port int) {
	defer client.Close()
	target := remapDialTarget(lookupForwardTarget(port))
	if target == "" {
		return
	}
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

func proxyConn(client net.Conn, target string) {
	defer client.Close()
	target = remapDialTarget(target)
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

func remapDialTarget(target string) string {
	if v := strings.TrimSpace(os.Getenv("SHIELD_FAKE_GOST_DIAL_REMAP")); v != "" {
		parts := strings.SplitN(v, "=", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == target {
			return strings.TrimSpace(parts[1])
		}
	}
	return target
}

func countMethod(method string) {
	n := apiMutations.Add(1)
	if path := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_COUNT_FILE")); path != "" {
		_ = os.WriteFile(path, []byte(strconv.FormatInt(n, 10)), 0o644)
	}
	key := "SHIELD_GOST_" + method + "_COUNT_FILE"
	if path := strings.TrimSpace(os.Getenv(key)); path != "" {
		raw, _ := os.ReadFile(path)
		prev, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
		_ = os.WriteFile(path, []byte(strconv.Itoa(prev+1)), 0o644)
	}
}
