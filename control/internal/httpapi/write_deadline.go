package httpapi

import (
	"net/http"
	"time"
)

// extendControlWriteDeadline raises the per-request write deadline above the
// http.Server WriteTimeout (60s) for long handlers such as SDK repack.
func extendControlWriteDeadline(w http.ResponseWriter, d time.Duration) {
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(d))
}