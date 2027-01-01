//go:build !linux

package ingresspolicy

func syncPlatform(string, []string, []int) error {
	return nil
}