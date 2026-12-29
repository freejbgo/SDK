// Package tcpaccept provides a bounded accept loop shared by proof TCP servers.
package tcpaccept

import (
	"errors"
	"io"
	"net"
)

// MaxConcurrent limits in-flight proof connection handlers (lab compose).
const MaxConcurrent = 256

var slots = make(chan struct{}, MaxConcurrent)

func acquire() bool {
	select {
	case slots <- struct{}{}:
		return true
	default:
		return false
	}
}

func release() {
	<-slots
}

// AcceptLoop serves ln until Accept returns a non-temporary error.
func AcceptLoop(ln net.Listener, handle func(net.Conn, io.Writer), log io.Writer) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		if !acquire() {
			_ = conn.Close()
			continue
		}
		go func(c net.Conn) {
			defer release()
			handle(c, log)
		}(conn)
	}
}
