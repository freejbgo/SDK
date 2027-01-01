//go:build !race

package agent_test

import "time"

func pollTimeout(d time.Duration) time.Duration {
	return d
}