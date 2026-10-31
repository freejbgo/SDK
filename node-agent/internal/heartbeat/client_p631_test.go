package heartbeat_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
)

func TestPostDoesNotFollow302RedirectP631(t *testing.T) {
	var redirectHits atomic.Int32
	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer redirectTarget.Close()

	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/node/heartbeat" {
			t.Errorf("path: %s", r.URL.Path)
		}
		w.Header().Set("Location", redirectTarget.URL+"/v1/node/heartbeat")
		w.WriteHeader(http.StatusFound)
	}))
	defer primary.Close()

	body, err := heartbeat.FirstBody()
	if err != nil {
		t.Fatalf("body: %v", err)
	}
	status, _, err := heartbeat.Post(context.Background(), primary.URL+"/v1/node/heartbeat", nodesecret.ValidTestSecret(), body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if status != http.StatusFound {
		t.Fatalf("status: %d want 302", status)
	}
	if redirectHits.Load() != 0 {
		t.Fatalf("redirect target requests: %d want 0", redirectHits.Load())
	}
}
