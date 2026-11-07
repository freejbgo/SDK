// Package alignfail restarts gost after repeated alignment failures.
package alignfail

// Tracker counts consecutive alignment failures and signals an immediate gost restart
// after three failures. Any success clears the count.
type Tracker struct {
	forceRestart chan struct{}
	consecutive  int
}

// NewTracker returns a tracker that sends on forceRestart when the third consecutive
// failure is recorded.
func NewTracker(forceRestart chan struct{}) *Tracker {
	return &Tracker{forceRestart: forceRestart}
}

// RecordSuccess clears the consecutive failure count.
func (t *Tracker) RecordSuccess() {
	t.consecutive = 0
}

// RecordFailure increments the failure count. On the third consecutive failure it
// signals forceRestart and resets the count to zero.
func (t *Tracker) RecordFailure() {
	t.consecutive++
	if t.consecutive >= 3 {
		t.consecutive = 0
		select {
		case t.forceRestart <- struct{}{}:
		default:
		}
	}
}
