package httpapi

import (
	"encoding/json"
	"testing"
)

func TestResolveSecondAddrPairOmitted(t *testing.T) {
	d, e, bad := resolveSecondAddrPair(nil, nil)
	if bad || d != nil || e != nil {
		t.Fatalf("omitted: d=%v e=%v bad=%v", d, e, bad)
	}
}

func TestResolveSecondAddrPairEmptyStrings(t *testing.T) {
	d, e, bad := resolveSecondAddrPair(json.RawMessage(`""`), json.RawMessage(`""`))
	if bad || d != nil || e != nil {
		t.Fatalf("empty: d=%v e=%v bad=%v", d, e, bad)
	}
}

func TestResolveSecondAddrPairJSONNull(t *testing.T) {
	_, _, bad := resolveSecondAddrPair(json.RawMessage(`null`), nil)
	if !bad {
		t.Fatal("expected invalid for dial null")
	}
}

func TestResolveSecondAddrPairOneKeyMissing(t *testing.T) {
	_, _, bad := resolveSecondAddrPair(json.RawMessage(`"2001:db8::1"`), nil)
	if !bad {
		t.Fatal("expected invalid when egress key missing")
	}
}
