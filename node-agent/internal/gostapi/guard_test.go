package gostapi_test

import (
	"testing"

	"shield/node-agent/internal/gostapi"
)

func TestMutatingDisabledByDefault(t *testing.T) {
	gostapi.DisallowMutatingAPI()
	if gostapi.MutatingAllowed() {
		t.Fatal("mutating API should default to disallowed")
	}
	gostapi.AllowMutatingAPI()
	if !gostapi.MutatingAllowed() {
		t.Fatal("expected allow after AllowMutatingAPI")
	}
	t.Cleanup(gostapi.DisallowMutatingAPI)
}
