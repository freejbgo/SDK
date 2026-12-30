package httpapi_test

import (
	"strings"
	"unicode"
)

// loginNameForTestEmail derives a stable login name from a test registration email.
func loginNameForTestEmail(email string) string {
	local := strings.Split(email, "@")[0]
	var b strings.Builder
	for _, r := range strings.ToLower(local) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
		} else if r == '-' || r == '.' {
			b.WriteRune('_')
		}
	}
	s := strings.Trim(b.String(), "_")
	if len(s) < 3 {
		s = s + "usr"
	}
	if len(s) > 32 {
		s = s[:32]
	}
	return s
}

func registerCustomerJSON(email string) string {
	ln := loginNameForTestEmail(email)
	return `{"loginName":"` + ln + `","email":"` + email + `","password":"secret-12"}`
}

func operatorLoginJSON() string {
	return `{"loginName":"admin","password":"op-secret-91"}`
}