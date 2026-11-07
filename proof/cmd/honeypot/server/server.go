// Package server implements the proof honeypot TCP acceptor (log peers, no reply).
package server

import (
	"fmt"
	"io"
	"net"
	"time"

	"shield/proof/internal/peerip"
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
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(peerip.ConnDeadline))

	peer := peerip.FromAddr(conn.RemoteAddr())
	if peer != "" {
		fmt.Fprintf(log, "peer %s accepted\n", peer)
	}
	_, _ = io.Copy(io.Discard, conn)
}
