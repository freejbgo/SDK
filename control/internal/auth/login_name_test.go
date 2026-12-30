package auth_test

import (
	"testing"

	"shield/control/internal/auth"
)

func TestNormalizeLoginNameAccepts(t *testing.T) {
	got, err := auth.NormalizeLoginName(" Admin_01 ")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != "admin_01" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeLoginNameRejectsShort(t *testing.T) {
	_, err := auth.NormalizeLoginName("ab")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizeLoginNameRejectsAtSign(t *testing.T) {
	_, err := auth.NormalizeLoginName("user@x")
	if err == nil {
		t.Fatal("expected error")
	}
}