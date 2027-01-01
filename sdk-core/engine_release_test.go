package sdkcore

import "testing"

func TestSessionReleaseEndpoint(t *testing.T) {
	got, ok := sessionReleaseEndpoint("https://shield.example/v1/session")
	if !ok || got != "https://shield.example/v1/session/release" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	if _, ok := sessionReleaseEndpoint("http://shield.example/v1/session"); ok {
		t.Fatal("expected http reject")
	}
}