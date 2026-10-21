package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strings"
)

// ListenAndServe accepts TCP on addr and handles the proof origin protocol.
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
	defer conn.Close()

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	if line != "ping\n" {
		return
	}

	peer := peerIP(conn.RemoteAddr())
	if peer != "" {
		fmt.Fprintf(log, "peer %s ping\n", peer)
	}
	_, _ = conn.Write([]byte("pong\n"))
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
