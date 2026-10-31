package gostapi

import "time"

const getServicesTimeout = 5 * time.Second

// GetServicesTimeoutForTest exposes the gost API GET timeout.
func GetServicesTimeoutForTest() time.Duration {
	return getServicesTimeout
}
