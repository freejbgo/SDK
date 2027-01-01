//go:build linux

package ingresspolicy

import (
	"reflect"
	"testing"
)

func TestClassifyEntry(t *testing.T) {
	tests := []struct {
		raw       string
		wantPref  string
		wantR4    string
		wantR6    string
		wantError bool
	}{
		{raw: "203.0.113.8/32", wantPref: "203.0.113.8/32"},
		{raw: "203.0.113.8", wantPref: "203.0.113.8/32"},
		{raw: "203.0.113.10-203.0.113.20", wantR4: "203.0.113.10-203.0.113.20"},
		{raw: " ", wantError: true},
	}
	for _, tc := range tests {
		p, r4, r6, err := classifyEntry(tc.raw)
		if tc.wantError {
			if err == nil {
				t.Fatalf("%q: want error", tc.raw)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", tc.raw, err)
		}
		if p != tc.wantPref || r4 != tc.wantR4 || r6 != tc.wantR6 {
			t.Fatalf("%q: got pref=%q r4=%q r6=%q", tc.raw, p, r4, r6)
		}
	}
}

func TestSplitEntriesIPv4(t *testing.T) {
	n4, n6, r4, r6 := splitEntries([]string{"10.0.0.0/8", "203.0.113.10-203.0.113.20", "192.0.2.1"})
	if len(n6) != 0 || len(r6) != 0 {
		t.Fatalf("unexpected v6: n6=%v r6=%v", n6, r6)
	}
	wantN4 := []string{"10.0.0.0/8", "192.0.2.1/32"}
	if !reflect.DeepEqual(n4, wantN4) {
		t.Fatalf("nets4: %v want %v", n4, wantN4)
	}
	if len(r4) != 1 || r4[0] != "203.0.113.10-203.0.113.20" {
		t.Fatalf("ranges4: %v", r4)
	}
}