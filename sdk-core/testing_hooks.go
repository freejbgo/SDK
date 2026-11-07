package sdkcore

import "testing"

// SetSessionURLForTest sets SessionURL for the duration of t (serialized with testHookMu for -race).
func SetSessionURLForTest(t *testing.T, url string) {
	t.Helper()
	testHookMu.Lock()
	SessionURL = url
	testHookMu.Unlock()
	t.Cleanup(func() {
		testHookMu.Lock()
		SessionURL = ""
		testHookMu.Unlock()
	})
}
