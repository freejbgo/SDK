package alertnotify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/mail"
)

const dedupeTTL = time.Hour

// Start dispatches alert batches to the configured webhook on an interval.
func Start(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client) {
	go func() {
		_ = DispatchOnce(ctx, pool, rdb)
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = DispatchOnce(ctx, pool, rdb)
			}
		}
	}()
}

// DispatchOnce posts new alerts to the webhook (deduped in Redis).
func DispatchOnce(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client) error {
	items, err := List(ctx, pool)
	if err != nil || len(items) == 0 {
		return err
	}
	var pending []Alert
	for _, a := range items {
		key := dedupeKey(a)
		ok, err := rdb.SetNX(ctx, key, "1", dedupeTTL).Result()
		if err != nil || !ok {
			continue
		}
		pending = append(pending, a)
	}
	if len(pending) == 0 {
		return nil
	}
	payload := map[string]any{
		"source":    "shield-control",
		"sentAt":    time.Now().UTC().Format(time.RFC3339Nano),
		"itemCount": len(pending),
		"items":     pending,
	}
	if url, err := WebhookURL(ctx, pool); err == nil && strings.TrimSpace(url) != "" {
		_ = postWebhook(ctx, strings.TrimSpace(url), payload)
	}
	mailCfg, err := NotifyMail(ctx, pool)
	if err == nil && mailCfg.Enabled && strings.TrimSpace(mailCfg.To) != "" {
		if tr, ok := mail.LoadTransport(ctx, pool); ok {
			_ = mail.SendWithTransport(tr, mailCfg.From, strings.TrimSpace(mailCfg.To), "Shield alerts", formatAlertsText(pending))
		}
	}
	return nil
}

func formatAlertsText(items []Alert) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Shield: %d alert(s)\n\n", len(items))
	for _, a := range items {
		fmt.Fprintf(&b, "- [%s] %s", a.Kind, a.Summary)
		if a.CustomerLoginName != "" {
			fmt.Fprintf(&b, " (%s", a.CustomerLoginName)
			if a.CustomerEmail != "" {
				fmt.Fprintf(&b, "; %s", a.CustomerEmail)
			}
			b.WriteString(")")
		} else if a.CustomerEmail != "" {
			fmt.Fprintf(&b, " (%s)", a.CustomerEmail)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func dedupeKey(a Alert) string {
	switch a.Kind {
	case "node.offline":
		return "alert:dedupe:node:" + a.NodeID
	case "instance.expiring":
		return "alert:dedupe:instance:" + a.InstanceID
	default:
		return "alert:dedupe:other:" + a.Kind + ":" + a.Summary
	}
}

var webhookHTTP = webhookHTTPClient()

func postWebhook(ctx context.Context, url string, payload any) error {
	url = strings.TrimSpace(url)
	if !WebhookURLOK(url) {
		return fmt.Errorf("webhook url not allowed")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Shield-Control-Alerts/1")
	resp, err := webhookHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return nil
}

// TestWebhook sends the current alert snapshot immediately (no dedupe).
func TestWebhook(ctx context.Context, pool *pgxpool.Pool) error {
	url, err := WebhookURL(ctx, pool)
	if err != nil {
		return err
	}
	url = strings.TrimSpace(url)
	if url == "" {
		return fmt.Errorf("webhook not configured")
	}
	items, err := List(ctx, pool)
	if err != nil {
		return err
	}
	if items == nil {
		items = []Alert{}
	}
	return postWebhook(ctx, url, map[string]any{
		"source":    "shield-control",
		"test":      true,
		"sentAt":    time.Now().UTC().Format(time.RFC3339Nano),
		"itemCount": len(items),
		"items":     items,
	})
}