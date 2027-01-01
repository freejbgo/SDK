//go:build race

package agent_test

import "time"

func pollTimeout(d time.Duration) time.Duration {
	if d < 25*time.Second {
		return 25 * time.Second
	}
	return d
}