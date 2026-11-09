package sdkcore

import (
	"net/http"
	"testing"
	"time"
)

func TestBootstrapTransportTimeoutsP947(t *testing.T) {
	tr, ok := bootstrapTransport().(*http.Transport)
	if !ok {
		t.Fatalf("transport type %T", bootstrapTransport())
	}
	if tr.TLSHandshakeTimeout != 10*time.Second {
		t.Fatalf("TLSHandshakeTimeout=%v", tr.TLSHandshakeTimeout)
	}
	if tr.ResponseHeaderTimeout != 10*time.Second {
		t.Fatalf("ResponseHeaderTimeout=%v", tr.ResponseHeaderTimeout)
	}
}
