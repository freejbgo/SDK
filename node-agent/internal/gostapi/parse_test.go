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

func TestParseServiceListDataListNullP671(t *testing.T) {
	raw := []byte(`{"data":{"count":0,"list":null}}`)
	list, err := gostapi.ParseServiceList(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("len=%d", len(list))
	}
}

func TestParseServiceListServicesWrapperRejectedP653(t *testing.T) {
	raw := []byte(`{"services":[]}`)
	_, err := gostapi.ParseServiceList(raw)
	if err == nil {
		t.Fatal("expected error for services wrapper shape")
	}
}
