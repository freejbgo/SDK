package supervisor_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"shield/node-agent/internal/supervisor"
)

func TestSupervisorRestartsFakeGostP619(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "child.pid")
	script := filepath.Join(dir, "fake-gost.sh")
	if err := os.WriteFile(script, []byte(fmt.Sprintf(`#!/bin/sh
echo $$ > %q
trap "exit 0" TERM INT
while true; do sleep 1; done
`, pidFile)), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	pids := make([]int, 0, 4)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = supervisor.RunSupervise(ctx, supervisor.Config{
			GostBin:     script,
			ExtraArgs:   nil,
			WorkDir:     dir,
			ChildStdout: io.Discard,
			ChildStderr: io.Discard,
			OnChildStart: func(pid int) {
				mu.Lock()
				pids = append(pids, pid)
				mu.Unlock()
			},
		})
	}()

	deadline := time.Now().Add(45 * time.Second)
	for {
		mu.Lock()
		n := len(pids)
		mu.Unlock()
		if n >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("supervisor did not start child")
		}
		time.Sleep(20 * time.Millisecond)
	}

	mu.Lock()
	firstPID := pids[0]
	mu.Unlock()
	if err := syscall.Kill(firstPID, syscall.SIGKILL); err != nil {
		t.Fatalf("kill: %v", err)
	}

	recoverBy := time.Now().Add(45 * time.Second)
	for {
		mu.Lock()
		n := len(pids)
		last := 0
		if n > 0 {
			last = pids[n-1]
		}
		mu.Unlock()
		if n >= 2 && last != firstPID {
			break
		}
		if time.Now().After(recoverBy) {
			t.Fatalf("no restart within 45s, pids=%v", pids)
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	<-done
}

func TestT2RecoversAfterSupervisedGostKillP619(t *testing.T) {
	gostBin, err := exec.LookPath("gost")
	if err != nil {
		if p := os.Getenv("GOST_BIN"); p != "" {
			gostBin = p
		} else {
			t.Skip("gost not available for T2 recovery test")
		}
	}

	originLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("origin listen: %v", err)
	}
	defer originLn.Close()
	originAddr := originLn.Addr().String()
	go acceptPingOrigin(t, originLn)

	proxyPort := freePort(t)
	args := supervisor.SplitArgs(fmt.Sprintf("-L tcp://127.0.0.1:%d -F tcp://%s", proxyPort, originAddr))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var childPID int
	go func() {
		_ = supervisor.RunSupervise(ctx, supervisor.Config{
			GostBin:     gostBin,
			ExtraArgs:   args,
			WorkDir:     t.TempDir(),
			ChildStdout: io.Discard,
			ChildStderr: io.Discard,
			OnChildStart: func(pid int) {
				mu.Lock()
				childPID = pid
				mu.Unlock()
			},
		})
	}()

	waitTCP(t, proxyPort, 10*time.Second)
	if err := pingPong(t, proxyPort); err != nil {
		t.Fatalf("before kill: %v", err)
	}

	mu.Lock()
	pid := childPID
	mu.Unlock()
	if pid == 0 {
		t.Fatal("missing gost pid")
	}
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatalf("kill gost: %v", err)
	}

	waitTCP(t, proxyPort, 30*time.Second)
	if err := pingPong(t, proxyPort); err != nil {
		t.Fatalf("after kill: %v", err)
	}
}

func acceptPingOrigin(t *testing.T, ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			buf := make([]byte, 16)
			n, err := io.ReadFull(c, buf[:5])
			if err != nil || string(buf[:n]) != "ping\n" {
				return
			}
			_, _ = c.Write([]byte("pong\n"))
		}(conn)
	}
}

func pingPong(t *testing.T, port int) error {
	t.Helper()
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("ping\n")); err != nil {
		return err
	}
	buf := make([]byte, 8)
	n, err := io.ReadFull(conn, buf[:5])
	if err != nil {
		return err
	}
	if string(buf[:n]) != "pong\n" {
		return fmt.Errorf("got %q", buf[:n])
	}
	return nil
}

func waitTCP(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("port %d not ready within %v", port, timeout)
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	tcpAddr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatal("addr type")
	}
	return tcpAddr.Port
}
