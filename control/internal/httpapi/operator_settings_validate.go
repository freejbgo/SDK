package httpapi

import (
	"strings"
	"unicode/utf8"

	"shield/control/internal/databackup"
)

func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}

func titleFieldLenOK(s string) bool {
	n := runeLen(s)
	return n >= 1 && n <= 64
}

func footerFieldLenOK(s string) bool {
	return runeLen(s) <= 512
}

func pageSizeOK(n int) bool {
	return n >= 10 && n <= 100
}

func trialValueOK(n int) bool {
	return n > 0
}

func validateOperatorSettings(req operatorSettingsRequest) bool {
	if !validateOperatorTimezone(req.Timezone) {
		return false
	}
	if !titleFieldLenOK(req.ProductName) {
		return false
	}
	if !titleFieldLenOK(req.BrowserTitle) {
		return false
	}
	if !titleFieldLenOK(req.CustomerConsoleTitle) {
		return false
	}
	if !titleFieldLenOK(req.OperatorConsoleTitle) {
		return false
	}
	if !footerFieldLenOK(req.Footer) {
		return false
	}
	if !pageSizeOK(req.PageSize) {
		return false
	}
	if !trialValueOK(req.TrialDays) {
		return false
	}
	if !trialValueOK(req.TrialDeviceLimit) {
		return false
	}
	if !trialValueOK(req.TrialConcurrency) {
		return false
	}
	if !trialValueOK(req.TrialBandwidthMbps) {
		return false
	}
	if !alertWebhookURLOK(req.AlertWebhookURL) {
		return false
	}
	if !optionalEmailOK(req.OperatorNotifyEmail) {
		return false
	}
	if !optionalEmailOK(req.SMTPFrom) {
		return false
	}
	if !smtpPortOK(req.SMTPPort) {
		return false
	}
	if !smtpHostOK(req.SMTPHost) {
		return false
	}
	if !smtpUserOK(req.SMTPUser) {
		return false
	}
	if !consolePublicURLOK(req.ConsolePublicURL) {
		return false
	}
	if !backupSettingsOK(req) {
		return false
	}
	return true
}

func backupSettingsOK(req operatorSettingsRequest) bool {
	if !databackup.TimeLocalOK(req.BackupTimeLocal) {
		return false
	}
	if req.BackupRetentionDays < 1 || req.BackupRetentionDays > 90 {
		return false
	}
	if req.BackupEnabled && !databackup.DirectoryOK(req.BackupDirectory) {
		return false
	}
	return true
}

func optionalEmailOK(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	return strings.Contains(s, "@") && len(s) <= 254
}

func consolePublicURLOK(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	if len(s) > 2048 {
		return false
	}
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func normalizeOptionalHTTPURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return s
	}
	return "https://" + s
}

func normalizeBackupTimeLocal(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 5 && databackup.TimeLocalOK(s[:5]) {
		return s[:5]
	}
	return s
}

func smtpPortOK(n int) bool {
	return n >= 1 && n <= 65535
}

func smtpHostOK(raw string) bool {
	return runeLen(strings.TrimSpace(raw)) <= 253
}

func smtpUserOK(raw string) bool {
	return runeLen(raw) <= 254
}

func alertWebhookURLOK(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	if len(s) > 2048 {
		return false
	}
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}
