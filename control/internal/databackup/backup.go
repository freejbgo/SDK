package databackup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// HTML <input type="time"> may submit HH:MM or HH:MM:SS.
	timeLocalRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9](:[0-5][0-9])?$`)

	ErrBackupDisabled        = errors.New("backup disabled")
	ErrInvalidBackupDirectory = errors.New("invalid backup directory")
)

type Settings struct {
	Enabled        bool
	Directory      string
	TimeLocal      string
	RetentionDays  int
	Timezone       string
	LastSuccessAt  *time.Time
}

func LoadSettings(ctx context.Context, pool *pgxpool.Pool) (Settings, error) {
	var s Settings
	err := pool.QueryRow(ctx, `
		SELECT backup_enabled, backup_directory, backup_time_local, backup_retention_days,
			timezone, backup_last_success_at
		FROM system_settings WHERE id = 1
	`).Scan(&s.Enabled, &s.Directory, &s.TimeLocal, &s.RetentionDays, &s.Timezone, &s.LastSuccessAt)
	if err != nil {
		return Settings{}, err
	}
	return s, nil
}

func DirectoryOK(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || !filepath.IsAbs(dir) {
		return false
	}
	if strings.Contains(dir, "..") {
		return false
	}
	return true
}

func TimeLocalOK(t string) bool {
	return timeLocalRe.MatchString(strings.TrimSpace(t))
}

// RunNow dumps when scheduled backup is enabled in settings.
func RunNow(ctx context.Context, pool *pgxpool.Pool, databaseURL string) error {
	s, err := LoadSettings(ctx, pool)
	if err != nil {
		return err
	}
	if !s.Enabled {
		return ErrBackupDisabled
	}
	return runDump(ctx, pool, databaseURL, s)
}

// RunManual dumps on operator request; does not require backup_enabled.
func RunManual(ctx context.Context, pool *pgxpool.Pool, databaseURL string) error {
	s, err := LoadSettings(ctx, pool)
	if err != nil {
		return err
	}
	return runDump(ctx, pool, databaseURL, s)
}

func runDump(ctx context.Context, pool *pgxpool.Pool, databaseURL string, s Settings) error {
	dir := strings.TrimSpace(s.Directory)
	if !DirectoryOK(dir) {
		return ErrInvalidBackupDirectory
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.UTC
	}
	stamp := time.Now().In(loc).Format("20060102-150405")
	outPath := filepath.Join(dir, "shield-"+stamp+".dump")
	if err := pgDump(ctx, databaseURL, outPath); err != nil {
		return err
	}
	if err := pruneOld(ctx, dir, s.RetentionDays); err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `UPDATE system_settings SET backup_last_success_at = now() WHERE id = 1`)
	return err
}

func pgDump(ctx context.Context, databaseURL, outPath string) error {
	if _, err := exec.LookPath("pg_dump"); err != nil {
		return fmt.Errorf("pg_dump not found in PATH")
	}
	cmd := exec.CommandContext(ctx, "pg_dump", "-Fc", "-f", outPath, databaseURL)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg_dump: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func pruneOld(ctx context.Context, dir string, retentionDays int) error {
	if retentionDays < 1 {
		return nil
	}
	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "shield-") || !strings.HasSuffix(e.Name(), ".dump") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	_ = ctx
	return nil
}

func ShouldRunNow(s Settings, now time.Time) bool {
	if !s.Enabled || !DirectoryOK(s.Directory) || !TimeLocalOK(s.TimeLocal) {
		return false
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now = now.In(loc)
	hour, min, ok := parseLocalHourMin(s.TimeLocal)
	if !ok {
		return false
	}
	if now.Hour() != hour || now.Minute() != min {
		return false
	}
	if s.LastSuccessAt != nil {
		last := s.LastSuccessAt.In(loc)
		if last.Year() == now.Year() && last.YearDay() == now.YearDay() {
			return false
		}
	}
	return true
}

func parseLocalHourMin(timeLocal string) (hour, min int, ok bool) {
	parts := strings.Split(strings.TrimSpace(timeLocal), ":")
	if len(parts) < 2 {
		return 0, 0, false
	}
	hour, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || hour < 0 || hour > 23 || min < 0 || min > 59 {
		return 0, 0, false
	}
	return hour, min, true
}