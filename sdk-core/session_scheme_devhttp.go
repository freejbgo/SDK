//go:build devhttp

package sdkcore

func sessionSchemeAllowed(scheme, host string) bool {
	if scheme == "https" {
		return true
	}
	if scheme == "http" && host == "127.0.0.1" {
		return true
	}
	return false
}
