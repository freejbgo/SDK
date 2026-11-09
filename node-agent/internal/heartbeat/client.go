// Package heartbeat posts node status to the control plane and parses responses.
package heartbeat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	nodeSecretHeader           = "X-Node-Secret"
	maxHeartbeatResponseBytes  = 1 << 20
)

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
func Post(ctx context.Context, url, secret string, body []byte) (status int, respBody []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(nodeSecretHeader, secret)

	client := &http.Client{
		Timeout: postTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: heartbeatTransport(),
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxHeartbeatResponseBytes+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if int64(len(raw)) > maxHeartbeatResponseBytes {
		return resp.StatusCode, nil, fmt.Errorf("heartbeat response too large")
	}
	return resp.StatusCode, raw, nil
}

// IsUnauthorized reports whether the server rejected node credentials.
func IsUnauthorized(status int) bool {
	return status == http.StatusUnauthorized
}

// UnexpectedStatus formats an error for non-401/200 responses in strict tests.
func UnexpectedStatus(status int) error {
	return fmt.Errorf("unexpected heartbeat status: %d", status)
}
