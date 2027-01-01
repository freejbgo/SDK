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

// SetDeviceIDFileForTest redirects persisted device id to a temp file for the duration of t.
func SetDeviceIDFileForTest(t *testing.T, path string) {
	t.Helper()
	deviceIDMu.Lock()
	deviceIDFilePath = path
	deviceIDMu.Unlock()
	t.Cleanup(resetDeviceIDTestState)
}
