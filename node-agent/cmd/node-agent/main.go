package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/supervisor"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		runAgent()
	case "supervise":
		if err := runSuperviseOnly(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: node-agent run | node-agent supervise")
}

func runAgent() {
	cfg, err := nodeconfig.Load(nodeconfig.ConfigPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := nodeconfig.ValidateControlURL(cfg.ControlURL); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	code := agent.Run(agent.Options{
		Config:   cfg,
		GostBin:  envOr("GOST_BIN", "gost"),
		GostArgs: supervisor.SplitArgs(os.Getenv("GOST_ARGS")),
		WorkDir:  envOr("GOST_WORKDIR", "/var/empty"),
	})
	os.Exit(code)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func runSuperviseOnly() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return supervisor.RunSupervise(ctx, supervisor.Config{
		GostBin:   envOr("GOST_BIN", "gost"),
		ExtraArgs: supervisor.SplitArgs(os.Getenv("GOST_ARGS")),
		WorkDir:   envOr("GOST_WORKDIR", "/var/empty"),
	})
}
