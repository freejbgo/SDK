package startup

import "log"

// LogReady records that the HTTP server is about to listen. It must not log secrets.
func LogReady(addr string) {
	log.Printf("control listening on %s", addr)
}
