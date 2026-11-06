package supervisor_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"shield/node-agent/internal/supervisor"
)

func TestSupervisorForceRestartImmediateP635(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	script := filepath.Join(dir, "fake-gost.sh")
	if err := os.WriteFile(script, []byte(`#!/bin/sh
exec sleep 3600
`), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	forceRestart := make(chan struct{}, 1)

	var mu sync.Mutex
	pids := make([]int, 0, 4)
	superviseDone := make(chan struct{})
	go func() {
		defer close(superviseDone)
		_ = supervisor.RunSupervise(ctx, supervisor.Config{
			GostBin:      script,
			WorkDir:      dir,
			ForceRestart: forceRestart,
			ChildStdout:  io.Discard,
			ChildStderr:  io.Discard,
			OnChildStart: func(pid int) {
				mu.Lock()
				pids = append(pids, pid)
				mu.Unlock()
			},
		})
	}()

	// Under parallel package tests, the first exec can be delayed on a busy or ballooned VM.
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
	first := pids[0]
	mu.Unlock()

	forceRestart <- struct{}{}

	restartBy := time.Now().Add(15 * time.Second)
	for {
		mu.Lock()
		n := len(pids)
		last := 0
		if n > 0 {
			last = pids[n-1]
		}
		mu.Unlock()
		if n >= 2 && last != first {
			break
		}
		if time.Now().After(restartBy) {
			t.Fatalf("force restart did not start new child within 15s, pids=%v", pids)
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-superviseDone
}
