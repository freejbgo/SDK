//go:build linux

package sdkcore

import (
	"bytes"
	"testing"
)

func TestEngineLogValuesP785(t *testing.T) {
	resetEngineGlobals(t)
	var logBuf bytes.Buffer
	lines := forwardPingPongT2Log(t, &logBuf)
	if len(lines) == 0 {
		t.Fatal("stderr has no JSON log lines after init and forward")
	}

	t.Run("noSessionKey", func(t *testing.T) {
		assertEngineLogValuesP785(t, lines, "sk-test-91")
	})
	t.Run("noAuthorization", func(t *testing.T) {
		assertEngineLogValuesP785(t, lines, "Authorization")
	})
	t.Run("stillJSON", func(t *testing.T) {
		if len(lines) == 0 {
			t.Fatal("expected log lines")
		}
	})
}
