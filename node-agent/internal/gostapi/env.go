package gostapi

import (
	"os"
	"strings"
)

func effectiveAPIBase() string {
	if apiBaseURL != defaultAPIBase {
		return apiBaseURL
	}
	if b := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_BASE")); b != "" {
		return strings.TrimRight(b, "/")
	}
	if p := strings.TrimSpace(os.Getenv("SHIELD_GOST_API_PORT")); p != "" {
		return "http://127.0.0.1:" + p
	}
	return defaultAPIBase
}

func effectiveServicesURL() string {
	if servicesGETURL != defaultServicesURL {
		return servicesGETURL
	}
	return effectiveAPIBase() + "/config/services"
}
