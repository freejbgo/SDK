package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func handlePatchOperatorSettings(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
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

		patchKeys, patchRaw, ok := decodeOperatorSettingsPatch(w, r)
		if !ok {
			return
		}

		merged, ok := loadOperatorSettingsRequest(r.Context(), pool)
		if !ok {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if err := applyOperatorSettingsPatch(&merged, patchRaw); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		normalizeOperatorSettingsPatchFields(&merged, patchKeys)
		if !validateOperatorSettingsPatch(merged, patchKeys) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		var smtpPW *string
		if raw, ok := patchRaw["smtpPassword"]; ok {
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if strings.TrimSpace(s) != "" {
				smtpPW = &s
			}
		}
		if err := saveOperatorSettingsRequest(r.Context(), pool, merged, smtpPW); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func decodeOperatorSettingsPatch(w http.ResponseWriter, r *http.Request) (map[string]struct{}, map[string]json.RawMessage, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLoginBodyBytes))
	dec.DisallowUnknownFields()
	var raw map[string]json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "body_too_large", "body too large")
			return nil, nil, false
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
		return nil, nil, false
	}
	if len(raw) == 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
		return nil, nil, false
	}
	allowed := make(map[string]struct{}, len(operatorSettingsRequiredKeys))
	for _, k := range operatorSettingsRequiredKeys {
		allowed[k] = struct{}{}
	}
	patchKeys := make(map[string]struct{}, len(raw))
	for k := range raw {
		if k == "backupLastSuccessAt" {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return nil, nil, false
		}
		if k == "smtpPassword" {
			patchKeys[k] = struct{}{}
			continue
		}
		if _, ok := allowed[k]; !ok {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return nil, nil, false
		}
		patchKeys[k] = struct{}{}
	}
	return patchKeys, raw, true
}

func applyOperatorSettingsPatch(merged *operatorSettingsRequest, patch map[string]json.RawMessage) error {
	cur, err := json.Marshal(merged)
	if err != nil {
		return err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(cur, &m); err != nil {
		return err
	}
	for k, v := range patch {
		m[k] = v
	}
	out, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(out, merged)
}

func normalizeOperatorSettingsPatchFields(merged *operatorSettingsRequest, patchKeys map[string]struct{}) {
	if _, ok := patchKeys["alertWebhookUrl"]; ok {
		merged.AlertWebhookURL = normalizeOptionalHTTPURL(merged.AlertWebhookURL)
	}
	if _, ok := patchKeys["consolePublicUrl"]; ok {
		merged.ConsolePublicURL = normalizeOptionalHTTPURL(merged.ConsolePublicURL)
	}
	if _, ok := patchKeys["backupTimeLocal"]; ok {
		merged.BackupTimeLocal = normalizeBackupTimeLocal(merged.BackupTimeLocal)
	}
	if patchTouchesBackup(patchKeys) && merged.BackupEnabled && strings.TrimSpace(merged.BackupDirectory) == "" {
		merged.BackupDirectory = "/var/lib/shield/backups"
	}
	if _, ok := patchKeys["trialDeviceLimit"]; ok {
		merged.TrialConcurrency = merged.TrialDeviceLimit
	}
}

func patchTouchesBackup(patchKeys map[string]struct{}) bool {
	for _, k := range []string{"backupEnabled", "backupDirectory", "backupTimeLocal", "backupRetentionDays"} {
		if _, ok := patchKeys[k]; ok {
			return true
		}
	}
	return false
}

func validateOperatorSettingsPatch(merged operatorSettingsRequest, patchKeys map[string]struct{}) bool {
	if _, ok := patchKeys["timezone"]; ok && !validateOperatorTimezone(merged.Timezone) {
		return false
	}
	if _, ok := patchKeys["productName"]; ok && !titleFieldLenOK(merged.ProductName) {
		return false
	}
	if _, ok := patchKeys["browserTitle"]; ok && !titleFieldLenOK(merged.BrowserTitle) {
		return false
	}
	if _, ok := patchKeys["customerConsoleTitle"]; ok && !titleFieldLenOK(merged.CustomerConsoleTitle) {
		return false
	}
	if _, ok := patchKeys["operatorConsoleTitle"]; ok && !titleFieldLenOK(merged.OperatorConsoleTitle) {
		return false
	}
	if _, ok := patchKeys["footer"]; ok && !footerFieldLenOK(merged.Footer) {
		return false
	}
	if _, ok := patchKeys["pageSize"]; ok && !pageSizeOK(merged.PageSize) {
		return false
	}
	if _, ok := patchKeys["trialDays"]; ok && !trialValueOK(merged.TrialDays) {
		return false
	}
	if _, ok := patchKeys["trialDeviceLimit"]; ok && !trialValueOK(merged.TrialDeviceLimit) {
		return false
	}
	if _, ok := patchKeys["trialMaxInstances"]; ok && !trialValueOK(merged.TrialMaxInstances) {
		return false
	}
	if _, ok := patchKeys["trialBandwidthMbps"]; ok && !trialValueOK(merged.TrialBandwidthMbps) {
		return false
	}
	if _, ok := patchKeys["alertWebhookUrl"]; ok && !alertWebhookURLOK(merged.AlertWebhookURL) {
		return false
	}
	if _, ok := patchKeys["operatorNotifyEmail"]; ok && !optionalEmailOK(merged.OperatorNotifyEmail) {
		return false
	}
	if _, ok := patchKeys["smtpFrom"]; ok && !optionalEmailOK(merged.SMTPFrom) {
		return false
	}
	if _, ok := patchKeys["smtpPort"]; ok && !smtpPortOK(merged.SMTPPort) {
		return false
	}
	if _, ok := patchKeys["smtpHost"]; ok && !smtpHostOK(merged.SMTPHost) {
		return false
	}
	if _, ok := patchKeys["smtpUser"]; ok && !smtpUserOK(merged.SMTPUser) {
		return false
	}
	if _, ok := patchKeys["consolePublicUrl"]; ok && !consolePublicURLOK(merged.ConsolePublicURL) {
		return false
	}
	if patchTouchesBackup(patchKeys) && !backupSettingsOK(merged) {
		return false
	}
	return true
}

func loadOperatorSettingsRequest(ctx context.Context, pool *pgxpool.Pool) (operatorSettingsRequest, bool) {
	var req operatorSettingsRequest
	err := pool.QueryRow(ctx, `
		SELECT product_name, browser_title, customer_console_title, operator_console_title,
			footer, show_version, timezone, page_size, registration_enabled,
			email_verification_required, trial_days, trial_device_limit,
			trial_max_instances, trial_concurrency, trial_bandwidth_mbps, alert_webhook_url,
			mail_enabled, smtp_host, smtp_port, smtp_user, smtp_from, console_public_url, operator_notify_email,
			backup_enabled, backup_directory, backup_time_local, backup_retention_days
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
		&req.TrialMaxInstances,
		&req.TrialConcurrency,
		&req.TrialBandwidthMbps,
		&req.AlertWebhookURL,
		&req.MailEnabled,
		&req.SMTPHost,
		&req.SMTPPort,
		&req.SMTPUser,
		&req.SMTPFrom,
		&req.ConsolePublicURL,
		&req.OperatorNotifyEmail,
		&req.BackupEnabled,
		&req.BackupDirectory,
		&req.BackupTimeLocal,
		&req.BackupRetentionDays,
	)
	if err != nil {
		return operatorSettingsRequest{}, false
	}
	return req, true
}

func saveOperatorSettingsRequest(ctx context.Context, pool *pgxpool.Pool, req operatorSettingsRequest, smtpPassword *string) error {
	req.TrialConcurrency = req.TrialDeviceLimit
	args := []any{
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
		req.TrialMaxInstances,
		req.AlertWebhookURL,
		req.MailEnabled,
		strings.TrimSpace(req.SMTPHost),
		req.SMTPPort,
		strings.TrimSpace(req.SMTPUser),
		req.SMTPFrom,
		req.ConsolePublicURL,
		req.OperatorNotifyEmail,
		req.BackupEnabled,
		req.BackupDirectory,
		req.BackupTimeLocal,
		req.BackupRetentionDays,
	}
	sql := `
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
			trial_max_instances = $15,
			alert_webhook_url = $16,
			mail_enabled = $17,
			smtp_host = $18,
			smtp_port = $19,
			smtp_user = $20,
			smtp_from = $21,
			console_public_url = $22,
			operator_notify_email = $23,
			backup_enabled = $24,
			backup_directory = $25,
			backup_time_local = $26,
			backup_retention_days = $27`
	if smtpPassword != nil {
		sql += `, smtp_password = $28 WHERE id = 1`
		args = append(args, *smtpPassword)
	} else {
		sql += ` WHERE id = 1`
	}
	_, err := pool.Exec(ctx, sql, args...)
	return err
}