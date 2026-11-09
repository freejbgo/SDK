package sdkcore

import (
	"io"
	"net"
	"strings"
	"testing"
)

func TestPeelNodeProxyV1RejectsOversizedLineP947(t *testing.T) {
	client, server := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		payload := strings.Repeat("X", maxProxyV1LineBytes+50) + "\n"
		_, _ = io.WriteString(server, payload)
	}()
	t.Cleanup(func() {
		<-done
		_ = client.Close()
	})

	addr, conn := peelNodeProxyV1(client)
	if addr.IsValid() {
		t.Fatal("expected no player addr")
	}
	if conn == nil {
		t.Fatal("conn nil")
	}
	buf := make([]byte, 8)
	_, err := conn.Read(buf)
	if err == nil {
		t.Fatal("expected read error on capped PROXY line")
	}
}
