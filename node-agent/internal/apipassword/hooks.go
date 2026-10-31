package apipassword

import (
	"os"
	"strings"
)

// SetGenerateForTest replaces Generate until fn is nil (tests only).
func SetGenerateForTest(fn func() (string, error)) {
	generateHook = fn
}

var generateHook func() (string, error)

func generateFromTestEnv() (string, bool) {
	v := strings.TrimSpace(os.Getenv("SHIELD_TEST_GOST_API_PASSWORD"))
	if v == "" {
		return "", false
	}
	return v, true
}