package sessionurl

import "testing"

func TestSessionURLFromConsolePublicURL(t *testing.T) {
	got, err := SessionURLFromConsolePublicURL("https://111.aaa.com")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://api.aaa.com/v1/session" {
		t.Fatalf("got %q", got)
	}
	got, err = SessionURLFromConsolePublicURL("http://panel.game.example:8080/foo")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://api.game.example/v1/session" {
		t.Fatalf("got %q", got)
	}
	_, err = SessionURLFromConsolePublicURL("https://203.0.113.1")
	if err == nil {
		t.Fatal("expected error for IP")
	}
}