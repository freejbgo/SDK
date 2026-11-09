package httpapi

import (
	"net/http"
	"testing"
	"time"
)

func TestNewControlServerTimeoutsP945(t *testing.T) {
	srv := NewControlServer(":0", http.NotFoundHandler())
	if srv.ReadHeaderTimeout != controlReadHeaderTimeout {
		t.Fatalf("ReadHeaderTimeout=%v want %v", srv.ReadHeaderTimeout, controlReadHeaderTimeout)
	}
	if srv.ReadTimeout != controlReadTimeout {
		t.Fatalf("ReadTimeout=%v want %v", srv.ReadTimeout, controlReadTimeout)
	}
	if srv.WriteTimeout != controlWriteTimeout {
		t.Fatalf("WriteTimeout=%v want %v", srv.WriteTimeout, controlWriteTimeout)
	}
	if srv.IdleTimeout != controlIdleTimeout {
		t.Fatalf("IdleTimeout=%v want %v", srv.IdleTimeout, controlIdleTimeout)
	}
	if controlReadTimeout < time.Second {
		t.Fatalf("controlReadTimeout too small")
	}
}
