// Package align reconciles gost services with desired rules from the control plane.
package align

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strconv"

	"shield/node-agent/internal/clientca"
	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/shieldpaths"
)

// MaxGlobalRules is the platform-wide cap; keep in sync with control/internal/forwardrules.MaxGlobalRules.
const MaxGlobalRules = 51200

// Apply reconciles gost services with desired rules from the heartbeat response (§10).
func Apply(ctx context.Context, desired []heartbeat.DesiredService) error {
	if len(desired) > MaxGlobalRules {
		return fmt.Errorf("desired rules exceed %d", MaxGlobalRules)
	}
	raw, err := gostapi.GetServices(ctx)
	if err != nil {
		return err
	}
	existing, err := gostapi.ParseServiceList(raw)
	if err != nil {
		return err
	}

	desiredNames := make(map[string]struct{}, len(desired))
	for _, d := range desired {
		desiredNames[d.Name] = struct{}{}
	}

	deletedOrphan := false
	for _, svc := range existing {
		if !gostapi.IsRuleService(svc.Name) {
			continue
		}
		if _, ok := desiredNames[svc.Name]; ok {
			continue
		}
		if err := gostapi.DeleteService(ctx, svc.Name); err != nil {
			return err
		}
		deletedOrphan = true
	}
	if deletedOrphan {
		raw, err = gostapi.GetServices(ctx)
		if err != nil {
			return err
		}
	}

	for _, d := range desired {
		rawItem, ok, err := gostapi.ServiceRawByName(raw, d.Name)
		if err != nil {
			return err
		}
		if !ok {
			if err := clientca.WriteInstance(d.InstanceID, d.ClientCaPem); err != nil {
				return err
			}
			body, err := buildServiceJSON(d)
			if err != nil {
				return err
			}
			if err := gostapi.CreateService(ctx, body); err != nil {
				return err
			}
			continue
		}
		existing, err := gostapi.ParseRuleService(rawItem)
		if err != nil {
			return err
		}
		same, err := ruleServiceMatchesDesired(existing, d)
		if err != nil {
			return err
		}
		if err := clientca.WriteInstance(d.InstanceID, d.ClientCaPem); err != nil {
			return err
		}
		if same {
			continue
		}
		body, err := buildServiceJSON(d)
		if err != nil {
			return err
		}
		if err := gostapi.UpdateService(ctx, body); err != nil {
			return err
		}
	}

	keep := make(map[string]struct{}, len(desired))
	for _, d := range desired {
		keep[d.InstanceID] = struct{}{}
	}
	if err := clientca.RemoveOrphans(keep); err != nil {
		return err
	}
	return nil
}

func buildServiceJSON(d heartbeat.DesiredService) ([]byte, error) {
	origin := net.JoinHostPort(d.OriginHost, strconv.Itoa(d.OriginPort))
	addr := ":" + strconv.Itoa(d.ListenPort)
	caFile := shieldpaths.ClientCAPath(d.InstanceID)
	obj := map[string]any{
		"name": d.Name,
		"addr": addr,
		"handler": map[string]any{
			"type": "forward",
		},
		"listener": map[string]any{
			"type": "tls",
			"tls": map[string]any{
				"certFile": shieldpaths.ServerCert(),
				"keyFile":  shieldpaths.ServerKey(),
				"caFile":   caFile,
			},
		},
		"forwarder": map[string]any{
			"nodes": []any{
				map[string]any{
					"name": "origin",
					"addr": origin,
				},
			},
		},
	}
	return json.Marshal(obj)
}

// ApplyResponse parses a heartbeat body and runs alignment.
func ApplyResponse(ctx context.Context, respBody []byte) error {
	parsed, err := heartbeat.ParseResponse(respBody)
	if err != nil {
		return err
	}
	return Apply(ctx, parsed.Services)
}
