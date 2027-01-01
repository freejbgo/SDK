//go:build !linux

package ingresspolicy

func syncPlatform(string, []string) error {
	return nil
}