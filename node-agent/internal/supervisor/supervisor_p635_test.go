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
	"shield/testwait"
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
	testwait.PollUntil(t, 45*time.Second, "supervisor child start", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(pids) >= 1
	})

	mu.Lock()
	first := pids[0]
	mu.Unlock()

	forceRestart <- struct{}{}

	testwait.PollUntil(t, 15*time.Second, "force restart new child", func() bool {
		mu.Lock()
		defer mu.Unlock()
		n := len(pids)
		if n < 2 {
			return false
		}
		return pids[n-1] != first
	})
	cancel()
	<-superviseDone
}
