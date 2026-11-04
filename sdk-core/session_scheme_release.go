//go:build !devhttp

package sdkcore

func sessionSchemeAllowed(scheme, host string) bool {
	_ = host
	return scheme == "https"
}
