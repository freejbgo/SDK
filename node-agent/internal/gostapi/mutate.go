package gostapi

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

const defaultAPIBase = "http://127.0.0.1:18080"

var apiBaseURL = defaultAPIBase

func setAPIBaseURLForTest(u string) {
	if u == "" {
		apiBaseURL = defaultAPIBase
		return
	}
	apiBaseURL = u
}

func apiClient(ctx context.Context) (*http.Client, string, error) {
	password := os.Getenv("GOST_API_PASSWORD")
	if password == "" {
		return nil, "", fmt.Errorf("missing GOST_API_PASSWORD")
	}
	client := &http.Client{
		Timeout: getServicesTimeout,
		Transport: &http.Transport{
			Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
		},
	}
	return client, password, nil
}

// DeleteService removes one gost service by name.
func DeleteService(ctx context.Context, name string) error {
	if !MutatingAllowed() {
		return fmt.Errorf("gost mutating API disabled")
	}
	client, password, err := apiClient(ctx)
	if err != nil {
		return err
	}
	target := effectiveAPIBase() + "/config/services/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth("agent", password)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("gost DELETE %s: status %d", name, resp.StatusCode)
	}
	return nil
}

// UpdateService PUTs a full service body when an existing rule changed (§10).
func UpdateService(ctx context.Context, body []byte) error {
	if !MutatingAllowed() {
		return fmt.Errorf("gost mutating API disabled")
	}
	client, password, err := apiClient(ctx)
	if err != nil {
		return err
	}
	target := effectiveAPIBase() + "/config/services"
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("agent", password)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gost PUT /config/services: status %d", resp.StatusCode)
	}
	return nil
}

// CreateService POSTs a new service body (§10, fields from services.sample.json).
func CreateService(ctx context.Context, body []byte) error {
	if !MutatingAllowed() {
		return fmt.Errorf("gost mutating API disabled")
	}
	client, password, err := apiClient(ctx)
	if err != nil {
		return err
	}
	target := effectiveAPIBase() + "/config/services"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("agent", password)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("gost POST /config/services: status %d", resp.StatusCode)
	}
	return nil
}
