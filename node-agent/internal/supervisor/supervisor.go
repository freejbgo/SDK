// Package supervisor runs and restarts the local gost child for the node agent.
package supervisor

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"shield/node-agent/internal/apipassword"
)

// Config controls how the node agent supervises a gost child process.
type Config struct {
	GostBin      string
	ExtraArgs    []string
	WorkDir      string
	OnChildStart func(pid int)
	// ForceRestart receives signals to kill the current gost child and start a new one.
	ForceRestart <-chan struct{}
	// ChildStdout and ChildStderr default to os.Stdout and os.Stderr when nil.
	ChildStdout io.Writer
	ChildStderr io.Writer
}

// RunSupervise starts gost and restarts it when the child exits unexpectedly.
// It returns when ctx is cancelled or a start failure occurs after ctx is done.
func RunSupervise(ctx context.Context, cfg Config) error {
	if cfg.GostBin == "" {
		cfg.GostBin = "gost"
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = "/var/empty"
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		password, err := apipassword.Generate()
		if err != nil {
			return err
		}
		if err := os.Setenv("GOST_API_PASSWORD", password); err != nil {
			return err
		}

		args := []string{"-api", fmt.Sprintf("agent:%s@127.0.0.1:18080", password)}
		args = append(args, cfg.ExtraArgs...)

		cmd := exec.CommandContext(ctx, cfg.GostBin, args...)
		cmd.Dir = cfg.WorkDir
		stdout := cfg.ChildStdout
		if stdout == nil {
			stdout = io.Discard
		}
		stderr := cfg.ChildStderr
		if stderr == nil {
			stderr = io.Discard
		}
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		if err := cmd.Start(); err != nil {
			// Under heavy parallel tests or memory pressure, fork/exec can fail with
			// transient errors (e.g. EAGAIN). Retry instead of exiting supervision.
			if ctx.Err() != nil {
				return ctx.Err()
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(50 * time.Millisecond):
			}
			continue
		}
		if cfg.OnChildStart != nil {
			cfg.OnChildStart(cmd.Process.Pid)
		}

		waitDone := make(chan error, 1)
		go func(c *exec.Cmd) {
			waitDone <- c.Wait()
		}(cmd)

		select {
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			<-waitDone
			return ctx.Err()
		case <-cfg.ForceRestart:
			_ = cmd.Process.Kill()
			<-waitDone
			continue
		case err := <-waitDone:
			if ctx.Err() != nil {
				return ctx.Err()
			}
			_ = err
			continue
		}
	}
}

// SplitArgs splits a shell-style argument string on whitespace (no quoting).
func SplitArgs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	return strings.Fields(raw)
}
