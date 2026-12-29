package httpapi

import (
	"strings"
	"unicode/utf8"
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
	if !optionalEmailOK(req.SmtpFrom) {
		return false
	}
	if !consolePublicURLOK(req.ConsolePublicURL) {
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
