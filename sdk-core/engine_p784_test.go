//go:build linux

package sdkcore

import (
	"bytes"
	"testing"
)

func TestEngineLogShapeP784(t *testing.T) {
	resetEngineGlobals(t)
	var logBuf bytes.Buffer
	lines := forwardPingPongT2Log(t, &logBuf)

	t.Run("hasJSONLine", func(t *testing.T) {
		if len(lines) == 0 {
			t.Fatal("stderr has no JSON log lines after init and forward")
		}
	})
	t.Run("allowedFieldNames", func(t *testing.T) {
		assertEngineLogFieldNamesP784(t, lines)
	})
	t.Run("noPEMInValues", func(t *testing.T) {
		assertEngineLogNoPEMInValuesP784(t, lines)
	})
}
