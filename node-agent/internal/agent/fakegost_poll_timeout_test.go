//go:build !race

package agent_test

import "time"

func pollTimeout(d time.Duration) time.Duration {
	const floor = 20 * time.Second
	if d < floor {
		return floor
	}
	return d
}