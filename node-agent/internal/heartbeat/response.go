package heartbeat

import (
	"encoding/json"
	"fmt"
)

// DesiredService is one rule from a heartbeat response (§9.8).
type DesiredService struct {
	Name         string `json:"name"`
	ListenPort   int    `json:"listenPort"`
	OriginHost   string `json:"originHost"`
	OriginPort   int    `json:"originPort"`
	InstanceID   string `json:"instanceId"`
	ClientCaPem  string `json:"clientCaPem"`
}

// PortIPPolicy is per–listen-port ingress policy from control.
type PortIPPolicy struct {
	Ports   []int    `json:"ports"`
	Mode    string   `json:"mode"`
	Entries []string `json:"entries"`
}

// IPPolicy is the node ingress IP list from control (optional).
type IPPolicy struct {
	Mode         string         `json:"mode"`
	Entries      []string       `json:"entries"`
	PortPolicies []PortIPPolicy `json:"portPolicies,omitempty"`
}

// ResponseBody is the control plane heartbeat response (§9.8).
type ResponseBody struct {
	ConfigEpoch     int              `json:"configEpoch"`
	Services        []DesiredService `json:"services"`
	IngressIPPolicy *IPPolicy        `json:"ingressIpPolicy,omitempty"`
}

// ParseResponse decodes a heartbeat response body.
func ParseResponse(raw []byte) (ResponseBody, error) {
	var out ResponseBody
	if err := json.Unmarshal(raw, &out); err != nil {
		return ResponseBody{}, err
	}
	if out.Services == nil {
		return ResponseBody{}, fmt.Errorf("missing services")
	}
	return out, nil
}
