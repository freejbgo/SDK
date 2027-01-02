package main

import (
	"context"
	"fmt"
	"os"
	"time"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/alertnotify"
	"shield/control/internal/bootstrap"
	"shield/control/internal/databackup"
	"shield/control/internal/geoipupdate"
	"shield/control/internal/ca"
	"shield/control/internal/config"
	"shield/control/internal/httpapi"
	"shield/control/internal/instanceexpire"
	"shield/control/internal/migrate"
	"shield/control/internal/startup"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "migrate":
		if err := runMigrate(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "serve":
		if err := runServe(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "geoip-update":
		if err := runGeoIPUpdate(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: control migrate | control serve | control geoip-update")
}

func runMigrate() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	return migrate.Up(context.Background(), url)
}

func runServe() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	addr, err := config.HTTPAddr()
	if err != nil {
		return err
	}
	if _, err := config.TrustedProxies(); err != nil {
		return err
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return err
	}
	defer pool.Close()

	conn, err := pool.Acquire(context.Background())
	if err != nil {
		return err
	}
	err = migrate.RequireApplied(context.Background(), conn.Conn())
	conn.Release()
	if err != nil {
		return err
	}

	caDir, err := ca.Dir()
	if err != nil {
		return err
	}
	if err := ca.EnsureServerCAOnStartup(caDir); err != nil {
		return err
	}

	if err := bootstrap.EnsureSystemSettings(context.Background(), pool); err != nil {
		return err
	}
	if err := bootstrap.EnsureOperator(context.Background(), pool); err != nil {
		return err
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}
	redisOpts, err := redis.ParseURL(redisURL)
	if err != nil {
		return err
	}
	rdb := redis.NewClient(redisOpts)
	defer rdb.Close()

	startup.LogReady(addr)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	instanceexpire.Start(ctx, pool)
	alertnotify.Start(ctx, pool, rdb)
	databackup.Start(ctx, pool, rdb, url)
	geoipupdate.Start(ctx, rdb)
	return httpapi.ListenAndServe(ctx, addr, pool, rdb)
}

func runGeoIPUpdate() error {
	s := geoipupdate.LoadSettings()
	if !s.AutoEnabled {
		return fmt.Errorf("geoip update disabled")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	if err := geoipupdate.RunOnce(ctx); err != nil {
		return err
	}
	fmt.Printf("geoip update: ok %s\n", s.DBPath)
	return nil
}
