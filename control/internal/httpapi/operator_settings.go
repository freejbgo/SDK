package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type operatorSettingsRequest struct {
	ProductName               string `json:"productName"`
	BrowserTitle              string `json:"browserTitle"`
	CustomerConsoleTitle      string `json:"customerConsoleTitle"`
	OperatorConsoleTitle      string `json:"operatorConsoleTitle"`
	Footer                    string `json:"footer"`
	ShowVersion               bool   `json:"showVersion"`
	Timezone                  string `json:"timezone"`
	PageSize                  int    `json:"pageSize"`
	RegistrationEnabled       bool   `json:"registrationEnabled"`
	EmailVerificationRequired bool   `json:"emailVerificationRequired"`
	TrialDays                 int    `json:"trialDays"`
	TrialDeviceLimit          int    `json:"trialDeviceLimit"`
	TrialConcurrency          int    `json:"trialConcurrency"`
	TrialBandwidthMbps        int    `json:"trialBandwidthMbps"`
	AlertWebhookURL           string `json:"alertWebhookUrl"`
	MailEnabled               bool   `json:"mailEnabled"`
	SMTPFrom                  string `json:"smtpFrom"`
	ConsolePublicURL          string `json:"consolePublicUrl"`
	OperatorNotifyEmail       string `json:"operatorNotifyEmail"`
	BackupEnabled             bool   `json:"backupEnabled"`
	BackupDirectory           string `json:"backupDirectory"`
	BackupTimeLocal           string `json:"backupTimeLocal"`
	BackupRetentionDays       int    `json:"backupRetentionDays"`
	BackupLastSuccessAt       string `json:"backupLastSuccessAt,omitempty"`
}

var operatorSettingsRequiredKeys = []string{
	"productName",
	"browserTitle",
	"customerConsoleTitle",
	"operatorConsoleTitle",
	"footer",
	"showVersion",
	"timezone",
	"pageSize",
	"registrationEnabled",
	"emailVerificationRequired",
	"trialDays",
	"trialDeviceLimit",
	"trialConcurrency",
	"trialBandwidthMbps",
	"alertWebhookUrl",
	"mailEnabled",
	"smtpFrom",
	"consolePublicUrl",
	"operatorNotifyEmail",
	"backupEnabled",
	"backupDirectory",
	"backupTimeLocal",
	"backupRetentionDays",
}

func handleGetOperatorSettings(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		var req operatorSettingsRequest
		var backupLast *time.Time
		err := pool.QueryRow(r.Context(), `
			SELECT product_name, browser_title, customer_console_title, operator_console_title,
				footer, show_version, timezone, page_size, registration_enabled,
				email_verification_required, trial_days, trial_device_limit,
				trial_concurrency, trial_bandwidth_mbps, alert_webhook_url,
				mail_enabled, smtp_from, console_public_url, operator_notify_email,
				backup_enabled, backup_directory, backup_time_local, backup_retention_days, backup_last_success_at
			FROM system_settings WHERE id = 1
		`).Scan(
			&req.ProductName,
			&req.BrowserTitle,
			&req.CustomerConsoleTitle,
			&req.OperatorConsoleTitle,
			&req.Footer,
			&req.ShowVersion,
			&req.Timezone,
			&req.PageSize,
			&req.RegistrationEnabled,
			&req.EmailVerificationRequired,
			&req.TrialDays,
			&req.TrialDeviceLimit,
			&req.TrialConcurrency,
			&req.TrialBandwidthMbps,
			&req.AlertWebhookURL,
			&req.MailEnabled,
			&req.SMTPFrom,
			&req.ConsolePublicURL,
			&req.OperatorNotifyEmail,
			&req.BackupEnabled,
			&req.BackupDirectory,
			&req.BackupTimeLocal,
			&req.BackupRetentionDays,
			&backupLast,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if backupLast != nil {
			req.BackupLastSuccessAt = backupLast.UTC().Format(time.RFC3339)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(req)
	}
}

func handlePutOperatorSettings(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		req, ok := decodeOperatorSettingsRequest(w, r)
		if !ok {
			return
		}
		req.AlertWebhookURL = normalizeOptionalHTTPURL(req.AlertWebhookURL)
		req.ConsolePublicURL = normalizeOptionalHTTPURL(req.ConsolePublicURL)
		req.BackupTimeLocal = normalizeBackupTimeLocal(req.BackupTimeLocal)
		if !validateOperatorSettings(req) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		_, err := pool.Exec(r.Context(), `
			UPDATE system_settings SET
				product_name = $1,
				browser_title = $2,
				customer_console_title = $3,
				operator_console_title = $4,
				footer = $5,
				show_version = $6,
				timezone = $7,
				page_size = $8,
				registration_enabled = $9,
				email_verification_required = $10,
				trial_days = $11,
				trial_device_limit = $12,
				trial_concurrency = $13,
				trial_bandwidth_mbps = $14,
				alert_webhook_url = $15,
				mail_enabled = $16,
				smtp_from = $17,
				console_public_url = $18,
				operator_notify_email = $19,
				backup_enabled = $20,
				backup_directory = $21,
				backup_time_local = $22,
				backup_retention_days = $23
			WHERE id = 1`,
			req.ProductName,
			req.BrowserTitle,
			req.CustomerConsoleTitle,
			req.OperatorConsoleTitle,
			req.Footer,
			req.ShowVersion,
			req.Timezone,
			req.PageSize,
			req.RegistrationEnabled,
			req.EmailVerificationRequired,
			req.TrialDays,
			req.TrialDeviceLimit,
			req.TrialConcurrency,
			req.TrialBandwidthMbps,
			req.AlertWebhookURL,
			req.MailEnabled,
			req.SMTPFrom,
			req.ConsolePublicURL,
			req.OperatorNotifyEmail,
			req.BackupEnabled,
			req.BackupDirectory,
			req.BackupTimeLocal,
			req.BackupRetentionDays,
		)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func decodeOperatorSettingsRequest(w http.ResponseWriter, r *http.Request) (operatorSettingsRequest, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLoginBodyBytes))
	dec.DisallowUnknownFields()
	var raw map[string]json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "body_too_large", "body too large")
			return operatorSettingsRequest{}, false
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
		return operatorSettingsRequest{}, false
	}
	for _, key := range operatorSettingsRequiredKeys {
		if _, ok := raw[key]; !ok {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return operatorSettingsRequest{}, false
		}
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
		return operatorSettingsRequest{}, false
	}
	var req operatorSettingsRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
		return operatorSettingsRequest{}, false
	}
	return req, true
}

func validateOperatorTimezone(tz string) bool {
	if tz == "" || tz == "Local" {
		return false
	}
	loc, err := time.LoadLocation(tz)
	return err == nil && loc != nil
}
