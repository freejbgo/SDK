// Package nodeconfig loads the node agent JSON config and derives heartbeat URLs.
package nodeconfig

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strings"
)

const defaultConfigPath = "/etc/shield/node.json"

// File is the on-disk node agent configuration.
type File struct {
	ControlURL string `json:"controlUrl"`
	NodeID     string `json:"nodeId"`
	SecretFile string `json:"secretFile"`
}

// Load reads node configuration from path.
func Load(path string) (File, error) {
	if path == "" {
		path = defaultConfigPath
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	var cfg File
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return File{}, err
	}
	return cfg, nil
}

// ConfigPath returns the config file path from SHIELD_NODE_CONFIG or the default.
func ConfigPath() string {
	if p := strings.TrimSpace(os.Getenv("SHIELD_NODE_CONFIG")); p != "" {
		return p
	}
	return defaultConfigPath
}

// ValidateControlURL enforces §10 controlUrl rules (without trailing-slash normalization tests).
func ValidateControlURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("empty control url")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse control url: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid control url")
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		addr, err := netip.ParseAddr(host)
		if err != nil {
			return fmt.Errorf("http control url host must be 127.0.0.1")
		}
		if addr.Unmap() != netip.MustParseAddr("127.0.0.1") {
			return fmt.Errorf("http control url host must be 127.0.0.1")
		}
		return nil
	default:
		return fmt.Errorf("unsupported control url scheme")
	}
}

// HeartbeatURL joins controlUrl with the heartbeat path, trimming a trailing slash on the base.
func HeartbeatURL(controlURL string) (string, error) {
	if err := ValidateControlURL(controlURL); err != nil {
		return "", err
	}
	u, err := url.Parse(strings.TrimSpace(controlURL))
	if err != nil {
		return "", err
	}
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""
	base := strings.TrimRight(u.String(), "/")
	return base + "/v1/node/heartbeat", nil
}
