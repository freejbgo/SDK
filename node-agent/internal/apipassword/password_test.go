package apipassword_test

import (
	"testing"
	"unicode"

	"shield/node-agent/internal/apipassword"
)

func TestGenerateLengthAndLowerHex(t *testing.T) {
	p, err := apipassword.Generate()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(p) != 32 {
		t.Fatalf("len: %d", len(p))
	}
	for _, r := range p {
		if !unicode.Is(unicode.ASCII_Hex_Digit, r) || unicode.IsUpper(r) {
			t.Fatalf("char %q in %q", r, p)
		}
	}
}
