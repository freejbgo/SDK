package alignfail_test

import (
	"testing"

	"shield/node-agent/internal/alignfail"
)

func TestTrackerResetsOnSuccess(t *testing.T) {
	ch := make(chan struct{}, 1)
	tr := alignfail.NewTracker(ch)
	tr.RecordFailure()
	tr.RecordFailure()
	tr.RecordSuccess()
	tr.RecordFailure()
	tr.RecordFailure()
	tr.RecordFailure()
	select {
	case <-ch:
	default:
		t.Fatal("expected force restart after third failure following success reset")
	}
}

func TestTrackerForceRestartOnThirdFailure(t *testing.T) {
	ch := make(chan struct{}, 1)
	tr := alignfail.NewTracker(ch)
	tr.RecordFailure()
	tr.RecordFailure()
	tr.RecordFailure()
	select {
	case <-ch:
	default:
		t.Fatal("expected force restart signal")
	}
}
