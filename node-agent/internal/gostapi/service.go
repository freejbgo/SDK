package gostapi

import (
	"encoding/json"
	"fmt"
)

// ServiceRawByName returns the JSON object for one service from a GET list response.
func ServiceRawByName(raw []byte, name string) (json.RawMessage, bool, error) {
	items, err := serviceListItems(raw)
	if err != nil {
		return nil, false, err
	}
	for _, item := range items {
		var meta struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(item, &meta); err != nil {
			return nil, false, err
		}
		if meta.Name == name {
			return item, true, nil
		}
	}
	return nil, false, nil
}

// ParsedRuleService is the subset of gost service JSON used for alignment comparison (§10).
type ParsedRuleService struct {
	Addr       string
	OriginAddr string
	CertFile   string
	KeyFile    string
	CAFile     string
}

// ParseRuleService extracts comparison fields from one service object.
func ParseRuleService(raw json.RawMessage) (ParsedRuleService, error) {
	var obj struct {
		Addr string `json:"addr"`
		Listener struct {
			TLS struct {
				CertFile string `json:"certFile"`
				KeyFile  string `json:"keyFile"`
				CAFile   string `json:"caFile"`
			} `json:"tls"`
		} `json:"listener"`
		Forwarder struct {
			Nodes []struct {
				Addr string `json:"addr"`
			} `json:"nodes"`
		} `json:"forwarder"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return ParsedRuleService{}, err
	}
	if obj.Addr == "" || len(obj.Forwarder.Nodes) == 0 || obj.Forwarder.Nodes[0].Addr == "" {
		return ParsedRuleService{}, fmt.Errorf("incomplete service")
	}
	return ParsedRuleService{
		Addr:       obj.Addr,
		OriginAddr: obj.Forwarder.Nodes[0].Addr,
		CertFile:   obj.Listener.TLS.CertFile,
		KeyFile:    obj.Listener.TLS.KeyFile,
		CAFile:     obj.Listener.TLS.CAFile,
	}, nil
}
