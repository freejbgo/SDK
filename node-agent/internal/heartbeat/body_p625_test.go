package heartbeat_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
)

func TestBuildInitialBodyWithoutServerCertP625(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "server.crt")
	heartbeat.SetServerCertPathForTest(missing)
	t.Cleanup(func() { heartbeat.SetServerCertPathForTest("") })

	raw, err := heartbeat.BuildInitialBody()
	if err != nil {
		t.Fatalf("BuildInitialBody: %v", err)
	}
	assertInitialPayloadP625(t, raw)
}

func TestFirstHeartbeatOnStubWithoutServerCertP625(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "server.crt")
	heartbeat.SetServerCertPathForTest(missing)
	t.Cleanup(func() { heartbeat.SetServerCertPathForTest("") })

	var got []byte
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/node/heartbeat" {
			t.Errorf("path: %s", r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		got = body
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()

	payload, err := heartbeat.BuildInitialBody()
	if err != nil {
		t.Fatalf("BuildInitialBody: %v", err)
	}
	status, _, err := heartbeat.Post(context.Background(), stub.URL+"/v1/node/heartbeat", nodesecret.ValidTestSecret(), payload)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status: %d", status)
	}
	assertInitialPayloadP625(t, got)
}

func assertInitialPayloadP625(t *testing.T, raw []byte) {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("json: %v", err)
	}
	for _, key := range []string{"configEpoch", "gostOk", "listeningPorts", "spkiSha256"} {
		if _, ok := m[key]; !ok {
			t.Fatalf("missing key %q in %s", key, string(raw))
		}
	}
	p, err := heartbeat.ParseInitialPayload(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if p.ConfigEpoch != 0 {
		t.Fatalf("configEpoch: %d want 0", p.ConfigEpoch)
	}
	if p.GostOk {
		t.Fatal("gostOk: want false")
	}
	if p.ListeningPorts == nil || len(p.ListeningPorts) != 0 {
		t.Fatalf("listeningPorts: %v want []", p.ListeningPorts)
	}
	if p.SpkiSha256 != "" {
		t.Fatalf("spkiSha256: %q want empty", p.SpkiSha256)
	}
}
