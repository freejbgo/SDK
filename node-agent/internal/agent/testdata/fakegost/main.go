// Command fakegost is a test double for gost: listens on SHIELD_FAKE_GOST_PORT until killed.
package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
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

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	<-sig
}
