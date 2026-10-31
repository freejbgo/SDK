package heartbeat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const nodeSecretHeader = "X-Node-Secret"

// FirstBody is the initial heartbeat payload before alignment (§10).
func FirstBody() ([]byte, error) {
	return json.Marshal(map[string]any{
		"configEpoch":    0,
		"gostOk":         false,
		"listeningPorts": []int{},
		"spkiSha256":     "",
	})
}

// Post sends one heartbeat request. Proxy environment variables are ignored.
// Redirect responses are not followed (§10); the status code of the first response is returned.
func Post(ctx context.Context, url, secret string, body []byte) (status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(nodeSecretHeader, secret)

	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: heartbeatTransport(),
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

// IsUnauthorized reports whether the server rejected node credentials.
func IsUnauthorized(status int) bool {
	return status == http.StatusUnauthorized
}

// UnexpectedStatus formats an error for non-401/200 responses in strict tests.
func UnexpectedStatus(status int) error {
	return fmt.Errorf("unexpected heartbeat status: %d", status)
}
