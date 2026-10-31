package agent

// ApplyHeartbeatStatusForTest exposes heartbeat status handling for tests.
func ApplyHeartbeatStatusForTest(status int) (exitCode int, stop bool) {
	return applyHeartbeatStatus(status)
}
