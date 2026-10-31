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
	var top []json.RawMessage
	if err := json.Unmarshal(raw, &top); err == nil {
		return parseServiceItems(top)
	}
	var wrapped struct {
		Data struct {
			List []json.RawMessage `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		return parseServiceItems(wrapped.Data.List)
	}
	var withServices struct {
		Services []json.RawMessage `json:"services"`
	}
	if err := json.Unmarshal(raw, &withServices); err == nil && withServices.Services != nil {
		return parseServiceItems(withServices.Services)
	}
	return nil, fmt.Errorf("unrecognized services JSON shape")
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
