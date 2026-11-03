package gostapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

const defaultServicesURL = "http://127.0.0.1:18080/config/services"

var servicesGETURL = defaultServicesURL

func setServicesURLForTest(u string) {
	if u == "" {
		servicesGETURL = defaultServicesURL
		return
	}
	servicesGETURL = u
}

// GetServices reads the current gost service list (§10). Each call uses a 5s timeout.
func GetServices(ctx context.Context) ([]byte, error) {
	n := alignGetCallCount.Add(1)
	maybeDelayGetServices(n)
	password := os.Getenv("GOST_API_PASSWORD")
	if password == "" {
		return nil, fmt.Errorf("missing GOST_API_PASSWORD")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, effectiveServicesURL(), nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth("agent", password)

	client := &http.Client{
		Timeout: getServicesTimeout,
		Transport: &http.Transport{
			Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gost GET /config/services: status %d", resp.StatusCode)
	}
	return raw, nil
}
