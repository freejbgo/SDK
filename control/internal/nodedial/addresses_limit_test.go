package nodedial_test

import (
	"errors"
	"fmt"
	"testing"

	"shield/control/internal/nodedial"
)

func TestParseCreateAddressLimitV4(t *testing.T) {
	dials := make([]string, nodedial.MaxDialV4+1)
	egress := make([]string, nodedial.MaxDialV4+1)
	for i := range dials {
		dials[i] = fmt.Sprintf("10.0.%d.%d", i/250+1, i%250+1)
		egress[i] = fmt.Sprintf("10.1.%d.%d", i/250+1, i%250+1)
	}
	_, err := nodedial.ParseCreate(dials, nil, egress, nil)
	if !errors.Is(err, nodedial.ErrAddressLimit) {
		t.Fatalf("expected ErrAddressLimit, got %v", err)
	}
}

func TestParseCreateAddressLimitTotal(t *testing.T) {
	v4 := make([]string, 300)
	v4eg := make([]string, 300)
	for i := range v4 {
		v4[i] = fmt.Sprintf("203.0.113.%d", (i%200)+1)
		v4eg[i] = fmt.Sprintf("203.0.113.%d", (i%200)+2)
	}
	v6 := make([]string, 213)
	v6eg := make([]string, 213)
	for i := range v6 {
		v6[i] = fmt.Sprintf("2001:db8:%x::1", i+1)
		v6eg[i] = fmt.Sprintf("2001:db8:%x::2", i+1)
	}
	_, err := nodedial.ParseCreate(v4, v6, v4eg, v6eg)
	if !errors.Is(err, nodedial.ErrAddressLimit) {
		t.Fatalf("expected ErrAddressLimit, got %v", err)
	}
}