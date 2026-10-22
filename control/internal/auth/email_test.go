package auth

import (
	"strings"
	"testing"
)

func TestNormalizeEmailRejectsNotAnEmail(t *testing.T) {
	_, err := NormalizeEmail("not-an-email")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizeEmailLowercases(t *testing.T) {
	email, err := NormalizeEmail("User@Example.com")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if email != "user@example.com" {
		t.Fatalf("email: %q", email)
	}
}

func TestNormalizeEmailTrimsWhitespace(t *testing.T) {
	email, err := NormalizeEmail(" user@example.com ")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if email != "user@example.com" {
		t.Fatalf("email: %q", email)
	}
}

func TestNormalizeEmailAcceptsMinimumLength(t *testing.T) {
	email, err := NormalizeEmail("a@b")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if email != "a@b" {
		t.Fatalf("email: %q", email)
	}
}

func TestNormalizeEmailAcceptsMaximumLength(t *testing.T) {
	want := strings.Repeat("a", 252) + "@b"
	if len(want) != 254 {
		t.Fatalf("length: %d", len(want))
	}
	email, err := NormalizeEmail(want)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if email != want {
		t.Fatalf("email: %q", email)
	}
}

func TestNormalizeEmailRejectsOverMaximumLength(t *testing.T) {
	tooLong := strings.Repeat("a", 253) + "@b"
	if len(tooLong) != 255 {
		t.Fatalf("length: %d", len(tooLong))
	}
	_, err := NormalizeEmail(tooLong)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizeEmailRejectsEmptyLocalOrDomain(t *testing.T) {
	for _, raw := range []string{"@b", "a@"} {
		_, err := NormalizeEmail(raw)
		if err == nil {
			t.Fatalf("%q: expected error", raw)
		}
	}
}

func TestNormalizeEmailRejectsNonASCII(t *testing.T) {
	_, err := NormalizeEmail("测@example.com")
	if err == nil {
		t.Fatal("expected error")
	}
}
