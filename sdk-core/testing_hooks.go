package sdkcore

import "testing"

func setSessionURLHook(url string) {
	testHookMu.Lock()
	SessionURL = url
	testHookMu.Unlock()
}

// SetSessionURLForTest sets SessionURL for the duration of t (serialized with testHookMu for -race).
func SetSessionURLForTest(t *testing.T, url string) {
	t.Helper()
	setSessionURLHook(url)
	t.Cleanup(func() { setSessionURLHook("") })
}
