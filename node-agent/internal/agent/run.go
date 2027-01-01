// Package agent implements the node agent heartbeat and alignment loop.
package agent

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shield/node-agent/internal/align"
	"shield/node-agent/internal/alignfail"
	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/ingresspolicy"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
	"shield/node-agent/internal/supervisor"
)

// Options configure the node agent run loop.
type Options struct {
	Config       nodeconfig.File
	GostBin      string
	GostArgs     []string
	WorkDir      string
	OnChildStart func(pid int)
	// Shutdown, when closed, stops the run loop with exit code 0 (tests only).
	Shutdown <-chan struct{}
	// OnAlignAttempt is invoked after GET /config/services on HTTP 200 heartbeats (tests).
	OnAlignAttempt func(err error, elapsed time.Duration)
	// HeartbeatInterval overrides the default 10s gap between heartbeat cycles (tests only).
	HeartbeatInterval time.Duration
	// GostChildStdout and GostChildStderr override supervised gost output (tests only).
	GostChildStdout io.Writer
	GostChildStderr io.Writer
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
		fmt.Fprintf(os.Stderr, "initial heartbeat body: %v\n", err)
		return 1
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	forceRestart := make(chan struct{}, 1)
	failTracker := alignfail.NewTracker(forceRestart)

	heartbeatInterval := 10 * time.Second
	if opts.HeartbeatInterval > 0 {
		heartbeatInterval = opts.HeartbeatInterval
	}

	superviseDone := make(chan error, 1)
	childStarted := make(chan struct{}, 1)
	go func() {
		superviseDone <- supervisor.RunSupervise(ctx, supervisor.Config{
			GostBin:      opts.GostBin,
			ExtraArgs:    opts.GostArgs,
			WorkDir:      opts.WorkDir,
			ForceRestart: forceRestart,
			ChildStdout:  opts.GostChildStdout,
			ChildStderr:  opts.GostChildStderr,
			OnChildStart: func(pid int) {
				if opts.OnChildStart != nil {
					opts.OnChildStart(pid)
				}
				select {
				case childStarted <- struct{}{}:
				default:
				}
			},
		})
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	childWait := time.NewTimer(5 * time.Second)
	defer childWait.Stop()
	select {
	case <-childStarted:
	case <-childWait.C:
	case <-sigCtx.Done():
		cancel()
		<-superviseDone
		return 0
	}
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
		status, respBody, err := heartbeat.Post(sigCtx, heartbeatURL, secret, body)
		if err != nil {
			if sigCtx.Err() != nil {
				cancel()
				<-superviseDone
				return 0
			}
			gostapi.DisallowMutatingAPI()
			failTracker.RecordFailure()
		} else {
			if code, stop := applyHeartbeatStatus(status); stop {
				cancel()
				<-superviseDone
				return code
			}
			if status == http.StatusOK {
				gostapi.AllowMutatingAPI()
				gostapi.ResetAlignGetCallCountForTest()
				alignStart := time.Now()
				parsed, parseErr := heartbeat.ParseResponse(respBody)
				alignErr := parseErr
				gostOk := false
				var listeningPorts []int
				if alignErr == nil {
					alignErr = align.Apply(sigCtx, parsed.Services)
				}
				if alignErr == nil {
					raw, err := gostapi.GetServices(sigCtx)
					if err != nil {
						alignErr = err
					} else {
						ports, err := gostapi.RuleListenPorts(raw)
						if err != nil {
							alignErr = err
						} else if !heartbeat.RuleListenPortsMatch(ports, parsed.Services) {
							alignErr = fmt.Errorf("gost rule ports mismatch")
						} else {
							gostOk = true
							listeningPorts = ports
						}
					}
				}
				if opts.OnAlignAttempt != nil {
					opts.OnAlignAttempt(alignErr, time.Since(alignStart))
				}
				if alignErr != nil {
					gostapi.DisallowMutatingAPI()
					failTracker.RecordFailure()
				} else {
					gostapi.AllowMutatingAPI()
					failTracker.RecordSuccess()
				}
				if parseErr == nil && parsed.IngressIPPolicy != nil {
					pol := parsed.IngressIPPolicy
					var syncErr error
					if len(pol.PortPolicies) > 0 {
						groups := make([]ingresspolicy.PortPolicy, 0, len(pol.PortPolicies))
						for _, g := range pol.PortPolicies {
							groups = append(groups, ingresspolicy.PortPolicy{
								Ports:   g.Ports,
								Mode:    g.Mode,
								Entries: g.Entries,
							})
						}
						syncErr = ingresspolicy.SyncPortPolicies(groups)
					} else {
						syncErr = ingresspolicy.Sync(pol.Mode, pol.Entries, listeningPorts)
					}
					if syncErr != nil {
						fmt.Fprintf(os.Stderr, "ingress ip policy: %v\n", syncErr)
					}
				}
				if parseErr == nil {
					if nextBody, err := heartbeat.BuildReportBody(parsed.ConfigEpoch, gostOk, listeningPorts); err != nil {
						fmt.Fprintf(os.Stderr, "heartbeat report body: %v\n", err)
						cancel()
						<-superviseDone
						return 1
					} else {
						body = nextBody
					}
				}
			} else if !heartbeat.IsUnauthorized(status) {
				failTracker.RecordFailure()
			}
		}

		select {
		case <-sigCtx.Done():
			cancel()
			<-superviseDone
			return 0
		case <-opts.Shutdown:
			cancel()
			<-superviseDone
			return 0
		case <-time.After(heartbeatInterval):
		}
	}
}

func applyHeartbeatStatus(status int) (exitCode int, stop bool) {
	if heartbeat.IsUnauthorized(status) {
		return 2, true
	}
	if status != http.StatusOK {
		gostapi.DisallowMutatingAPI()
	}
	return 0, false
}
