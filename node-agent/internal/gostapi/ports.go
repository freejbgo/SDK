package gostapi

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// RuleListenPorts returns listen ports for rule-* services from GET /config/services JSON.
func RuleListenPorts(raw []byte) ([]int, error) {
	items, err := serviceListItems(raw)
	if err != nil {
		return nil, err
	}
	var ports []int
	for _, item := range items {
		var meta struct {
			Name string `json:"name"`
			Addr string `json:"addr"`
		}
		if err := json.Unmarshal(item, &meta); err != nil {
			return nil, err
		}
		if !IsRuleService(meta.Name) {
			continue
		}
		port, err := parseColonPort(meta.Addr)
		if err != nil {
			return nil, fmt.Errorf("service %q: %w", meta.Name, err)
		}
		ports = append(ports, port)
	}
	sort.Ints(ports)
	return ports, nil
}

func serviceListItems(raw []byte) ([]json.RawMessage, error) {
	var top []json.RawMessage
	if err := json.Unmarshal(raw, &top); err == nil {
		return top, nil
	}
	var wrapped struct {
		Data struct {
			List []json.RawMessage `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Data.List != nil {
		return wrapped.Data.List, nil
	}
	var withServices struct {
		Services []json.RawMessage `json:"services"`
	}
	if err := json.Unmarshal(raw, &withServices); err == nil && withServices.Services != nil {
		return withServices.Services, nil
	}
	return nil, fmt.Errorf("unrecognized services JSON shape")
}

func parseColonPort(addr string) (int, error) {
	addr = strings.TrimSpace(addr)
	if !strings.HasPrefix(addr, ":") {
		return 0, fmt.Errorf("addr %q", addr)
	}
	port, err := strconv.Atoi(addr[1:])
	if err != nil || port <= 0 {
		return 0, fmt.Errorf("addr %q", addr)
	}
	return port, nil
}
