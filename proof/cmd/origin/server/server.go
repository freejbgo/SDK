// Package server implements the proof origin TCP ping/pong protocol.
package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"time"

	"shield/proof/internal/peerip"
	"shield/proof/internal/tcpaccept"
)

// ListenAndServe accepts TCP on addr and handles the proof origin protocol.
func ListenAndServe(addr string, log io.Writer) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return tcpaccept.AcceptLoop(ln, handleConn, log)
}

// Serve accepts connections on ln until it is closed.
func Serve(ln net.Listener, log io.Writer) error {
	return tcpaccept.AcceptLoop(ln, handleConn, log)
}

func handleConn(conn net.Conn, log io.Writer) {
	defer conn.Close()
	deadline := time.Now().Add(peerip.ConnDeadline)
	if err := conn.SetDeadline(deadline); err != nil {
		return
	}

	reader := bufio.NewReaderSize(conn, peerip.MaxOriginLineBytes)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return
	}
	if string(line) != "ping\n" {
		return
	}

	peer := peerip.FromAddr(conn.RemoteAddr())
	if peer != "" {
		fmt.Fprintf(log, "peer %s ping\n", peer)
	}
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write([]byte("pong\n")); err != nil {
		return
	}
}
