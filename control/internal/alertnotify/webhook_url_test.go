package alertnotify

import "testing"

func TestWebhookURLOK(t *testing.T) {
	ok := []string{
		"",
		"https://hooks.example.com/alerts",
		"http://203.0.113.10:8080/path",
	}
	for _, u := range ok {
		if !WebhookURLOK(u) {
			t.Fatalf("want ok: %q", u)
		}
	}
	bad := []string{
		"ftp://example.com/hook",
		"https://127.0.0.1/hook",
		"http://127.1/hook",
		"http://127.0.1/hook",
		"http://2130706433/hook",
		"https://localhost/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/internal",
		"http://[::1]/",
	}
	for _, u := range bad {
		if WebhookURLOK(u) {
			t.Fatalf("want reject: %q", u)
		}
	}
}