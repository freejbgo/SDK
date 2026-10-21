package server

import (
	"fmt"
	"io"
	"net"
	"net/netip"
	"strings"
)

// ListenAndServe accepts TCP on addr and records each peer without sending bytes.
func ListenAndServe(addr string, log io.Writer) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go handleConn(conn, log)
	}
}

// Serve accepts connections on ln until it is closed.
func Serve(ln net.Listener, log io.Writer) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go handleConn(conn, log)
	}
}

func handleConn(conn net.Conn, log io.Writer) {
	peer := peerIP(conn.RemoteAddr())
	if peer != "" {
		fmt.Fprintf(log, "peer %s accepted\n", peer)
	}
	_, _ = io.Copy(io.Discard, conn)
	conn.Close()
}

func peerIP(addr net.Addr) string {
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return ""
	}
	a, err := netip.ParseAddr(strings.Trim(host, "[]"))
	if err != nil {
		return ""
	}
	return a.Unmap().String()
}
