package agent_test

import (
	"fmt"
	"testing"

	"shield/node-agent/internal/gostapi"
)

func configureFakeGostAPI(t *testing.T) {
	t.Helper()
	apiPort := freePort(t)
	t.Setenv("SHIELD_GOST_API_PORT", itoa(apiPort))
	base := fmt.Sprintf("http://127.0.0.1:%d", apiPort)
	gostapi.SetAPIBaseURLForTest(base)
	gostapi.SetServicesURLForTest(base + "/config/services")
	t.Cleanup(func() {
		gostapi.SetAPIBaseURLForTest("")
		gostapi.SetServicesURLForTest("")
	})
}
