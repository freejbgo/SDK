// Package server implements the proof honeypot TCP acceptor (log peers, no reply).
package server

import (
	"fmt"
	"io"
	"net"
	"time"

	"shield/proof/internal/peerip"
	"shield/proof/internal/tcpaccept"
)

// ListenAndServe accepts TCP on addr and records each peer without sending bytes.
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
	if err := conn.SetDeadline(time.Now().Add(peerip.ConnDeadline)); err != nil {
		return
	}

	peer := peerip.FromAddr(conn.RemoteAddr())
	if peer != "" {
		fmt.Fprintf(log, "peer %s accepted\n", peer)
	}
	_ = conn.SetReadDeadline(time.Now().Add(peerip.HoneypotDrainDeadline))
	_, _ = io.CopyN(io.Discard, conn, peerip.MaxHoneypotDrainBytes)
}
