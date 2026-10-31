package gostapi_test

import (
	"testing"

	"shield/node-agent/internal/gostapi"
)

func TestParseServiceListDataListP640(t *testing.T) {
	raw := []byte(`{"data":{"list":[]}}`)
	list, err := gostapi.ParseServiceList(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("len=%d", len(list))
	}
}

func TestParseServiceListLegacyServices(t *testing.T) {
	raw := []byte(`{"services":[]}`)
	list, err := gostapi.ParseServiceList(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("len=%d", len(list))
	}
}
