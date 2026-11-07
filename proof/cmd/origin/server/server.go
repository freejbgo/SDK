// Package server implements the proof origin TCP ping/pong protocol.
package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"time"

	"shield/proof/internal/peerip"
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
	deadline := time.Now().Add(peerip.ConnDeadline)
	_ = conn.SetDeadline(deadline)

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	if line != "ping\n" {
		return
	}

	peer := peerip.FromAddr(conn.RemoteAddr())
	if peer != "" {
		fmt.Fprintf(log, "peer %s ping\n", peer)
	}
	_, _ = conn.Write([]byte("pong\n"))
}
