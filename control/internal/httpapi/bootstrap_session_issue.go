package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/ca"
)

type sessionBootstrapSuccess struct {
	ExpireAt time.Time
	Body     map[string]any
}

func trySessionBootstrap150(ctx context.Context, pool *pgxpool.Pool, r *http.Request, instanceID uuid.UUID) (*sessionBootstrapSuccess, error) {
	rules, err := loadSessionBootstrapRules(ctx, pool, instanceID)
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, nil
	}

	nodes, err := loadSessionQualifiedNodes(ctx, pool)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, nil
	}

	_, ready, ok := pickSessionAnchorNode(nodes, rules)
	if !ok || len(ready) == 0 {
		return nil, nil
	}

	accessPoints := buildSessionAccessPoints(nodes, ready)
	if len(accessPoints) == 0 {
		return nil, nil
	}

	caBase, err := ca.Dir()
	if err != nil {
		return nil, err
	}
	serverCAPEM, err := ca.ServerCACertPEM(caBase)
	if err != nil {
		return nil, err
	}

	var dbNow time.Time
	if err := pool.QueryRow(ctx, `SELECT now()`).Scan(&dbNow); err != nil {
		return nil, err
	}
	notBefore := dbNow.UTC().Add(-120 * time.Second)
	notAfter := dbNow.UTC().Add(1 * time.Hour)

	var (
		certPEM  []byte
		keyPEM   []byte
		serial   string
		inserted bool
	)
	for attempt := 0; attempt < 5; attempt++ {
		certPEM, keyPEM, serial, err = ca.IssueSessionClientCert(caBase, instanceID, notBefore, notAfter)
		if err != nil {
			return nil, err
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO sessions (instance_id, cert_serial, expire_at)
			VALUES ($1, $2, $3)
		`, instanceID, serial, notAfter)
		if err == nil {
			inserted = true
			break
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue
		}
		return nil, err
	}
	if !inserted {
		return nil, errors.New("session serial exhausted")
	}

	body := map[string]any{
		"code":           150,
		"rules":          buildSessionRulesJSON(ready),
		"accessPoints":   accessPoints,
		"clientCertPem":  string(certPEM),
		"clientKeyPem":   string(keyPEM),
		"serverCaPem":    string(serverCAPEM),
		"expireAt":       notAfter.UTC().Format(time.RFC3339Nano),
		"clientIp":       sessionClientIP(r),
	}
	return &sessionBootstrapSuccess{ExpireAt: notAfter, Body: body}, nil
}

func writeSessionBootstrap150(w http.ResponseWriter, success *sessionBootstrapSuccess) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(success.Body)
}
