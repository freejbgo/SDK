package agent

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
	"shield/node-agent/internal/supervisor"
)

// Options configure the node agent run loop.
type Options struct {
	Config    nodeconfig.File
	GostBin   string
	GostArgs  []string
	WorkDir   string
	OnChildStart func(pid int)
}

// Run validates configuration, supervises gost, and sends heartbeats to the control plane.
// It returns a process exit code.
func Run(opts Options) int {
	if opts.GostBin == "" {
		opts.GostBin = "gost"
	}
	if opts.WorkDir == "" {
		opts.WorkDir = "/var/empty"
	}

	secret, err := nodesecret.Read(opts.Config.SecretFile)
	if err != nil {
		return 2
	}
	heartbeatURL, err := nodeconfig.HeartbeatURL(opts.Config.ControlURL)
	if err != nil {
		return 2
	}
	body, err := heartbeat.BuildInitialBody()
	if err != nil {
		return 1
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	superviseDone := make(chan error, 1)
	go func() {
		superviseDone <- supervisor.RunSupervise(ctx, supervisor.Config{
			GostBin:      opts.GostBin,
			ExtraArgs:    opts.GostArgs,
			WorkDir:      opts.WorkDir,
			OnChildStart: opts.OnChildStart,
		})
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	tick := time.NewTimer(200 * time.Millisecond)
	defer tick.Stop()
	select {
	case <-tick.C:
	case <-sigCtx.Done():
		cancel()
		<-superviseDone
		return 0
	}

	for {
		status, err := heartbeat.Post(sigCtx, heartbeatURL, secret, body)
		if err != nil {
			cancel()
			<-superviseDone
			return 1
		}
		if heartbeat.IsUnauthorized(status) {
			cancel()
			<-superviseDone
			return 2
		}
		if status != http.StatusOK {
			// P622+ alignment not implemented; keep gost up for non-401 errors until later rows.
		}

		select {
		case <-sigCtx.Done():
			cancel()
			<-superviseDone
			return 0
		case <-time.After(10 * time.Second):
		}
	}
}
