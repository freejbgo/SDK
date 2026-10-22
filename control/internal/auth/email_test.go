package auth

import "testing"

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
