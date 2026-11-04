package sdkcore

import "testing"

func TestStopWithoutInitP758(t *testing.T) {
	resetEngineGlobals(t)

	if got := Stop(); got != 1 {
		t.Fatalf("Stop = %d, want 1", got)
	}
	if State() != 1 {
		t.Fatalf("State = %d, want 1", State())
	}
	if got := Stop(); got != 1 {
		t.Fatalf("second Stop = %d, want 1", got)
	}
	if State() != 1 {
		t.Fatalf("State after second Stop = %d, want 1", State())
	}
}
