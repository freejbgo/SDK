//go:build devhttp

package sdkcore

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestInitDevhttpLoopbackPostsBootstrap(t *testing.T) {
	var posts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/session" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if len(body) == 0 {
			t.Fatal("empty bootstrap body")
		}
		atomic.StoreInt32(&posts, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() {
		SessionURL = ""
		mu.Lock()
		state = 0
		mu.Unlock()
	})

	SessionURL = srv.URL + "/v1/session"

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 0 {
		t.Fatalf("Init = %d, want 0", got)
	}
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatal("expected bootstrap POST to test stub")
	}
}
