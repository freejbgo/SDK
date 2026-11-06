package config_test

import (
	"os"
	"testing"

	"shield/control/internal/config"
)

func TestHTTPAddrDefaultWhenUnset(t *testing.T) {
	os.Unsetenv("HTTP_ADDR")
	addr, err := config.HTTPAddr()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if addr != "127.0.0.1:8080" {
		t.Fatalf("addr: %q", addr)
	}
}

func TestHTTPAddrDefaultWhenEmpty(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	addr, err := config.HTTPAddr()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if addr != "127.0.0.1:8080" {
		t.Fatalf("addr: %q", addr)
	}
}

func TestHTTPAddrDefaultWhenWhitespaceOnly(t *testing.T) {
	t.Setenv("HTTP_ADDR", "   ")
	addr, err := config.HTTPAddr()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if addr != "127.0.0.1:8080" {
		t.Fatalf("addr: %q", addr)
	}
}

func TestHTTPAddrAcceptsTrimmedDefault(t *testing.T) {
	t.Setenv("HTTP_ADDR", "  127.0.0.1:8080  ")
	addr, err := config.HTTPAddr()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if addr != "127.0.0.1:8080" {
		t.Fatalf("addr: %q", addr)
	}
}

func TestHTTPAddrRejectsNonDefault(t *testing.T) {
	for _, addr := range []string{
		"0.0.0.0:8080",
		":8080",
		"127.0.0.1:9090",
		"[::1]:8080",
		"localhost:8080",
	} {
		t.Setenv("HTTP_ADDR", addr)
		_, err := config.HTTPAddr()
		if err == nil {
			t.Fatalf("HTTP_ADDR=%q: expected error", addr)
		}
	}
}
