package nodedial_test

import (
	"testing"

	"shield/control/internal/nodedial"
)

func TestParseCreateRequiresIPv4Dial(t *testing.T) {
	_, err := nodedial.ParseCreate([]string{"2001:db8::1"}, nil, []string{"2001:db8::1"}, nil)
	if err == nil {
		t.Fatal("expected error for ipv6-only dialAddrs")
	}
}

func TestParseCreateMultiV4(t *testing.T) {
	p, err := nodedial.ParseCreate(
		[]string{"203.0.113.10", "198.51.100.2"},
		nil,
		[]string{"203.0.113.10", "198.51.100.2"},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.AllDialAddrs()) != 2 {
		t.Fatalf("addrs: %v", p.AllDialAddrs())
	}
}