package gostapi

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ServiceSummary is a parsed gost service entry from GET /config/services.
type ServiceSummary struct {
	Name string
}

// ParseServiceList extracts service names from gost list JSON (§10).
func ParseServiceList(raw []byte) ([]ServiceSummary, error) {
	items, err := serviceListItems(raw)
	if err != nil {
		return nil, err
	}
	return parseServiceItems(items)
}

func parseServiceItems(items []json.RawMessage) ([]ServiceSummary, error) {
	out := make([]ServiceSummary, 0, len(items))
	for _, item := range items {
		var meta struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(item, &meta); err != nil {
			return nil, err
		}
		if meta.Name == "" {
			return nil, fmt.Errorf("service missing name")
		}
		out = append(out, ServiceSummary{Name: meta.Name})
	}
	return out, nil
}

// IsRuleService reports whether the name uses the rule- prefix.
func IsRuleService(name string) bool {
	return strings.HasPrefix(name, "rule-")
}
