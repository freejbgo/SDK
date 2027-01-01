package sdkcore

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const sessionReleaseTimeout = 5 * time.Second

// sessionReleaseObserver is nil in production; tests may count release POSTs.
var sessionReleaseObserver func()

func sessionReleaseEndpoint(sessionURL string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(sessionURL))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", false
	}
	p := strings.TrimSuffix(u.Path, "/")
	if !strings.HasSuffix(p, "/session") {
		return "", false
	}
	u.Path = p + "/release"
	return u.String(), true
}

func postSessionRelease(instanceID, key, certSerial, sessionURL string) {
	certSerial = strings.TrimSpace(strings.ToLower(certSerial))
	if instanceID == "" || key == "" || certSerial == "" {
		return
	}
	endpoint, ok := sessionReleaseEndpoint(sessionURL)
	if !ok {
		return
	}
	body, err := json.Marshal(map[string]string{
		"instanceId": instanceID,
		"key":        key,
		"certSerial": certSerial,
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), sessionReleaseTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Shield-SDK-Release/1")
	client := *bootstrapHTTPClient()
	client.Timeout = sessionReleaseTimeout
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if sessionReleaseObserver != nil {
		sessionReleaseObserver()
	}
}

func scheduleSessionRelease(instanceID, key, certSerial, sessionURL string) {
	if strings.TrimSpace(certSerial) == "" {
		return
	}
	go postSessionRelease(instanceID, key, certSerial, sessionURL)
}