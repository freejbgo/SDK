package heartbeat

import (
	"encoding/json"
	"os"

	"shield/node-agent/internal/servercert"
	"shield/node-agent/internal/shieldpaths"
)

const defaultServerCertPath = "/etc/shield/server.crt"

var serverCertPath = defaultServerCertPath

func setServerCertPathForTest(path string) {
	if path == "" {
		serverCertPath = defaultServerCertPath
		return
	}
	serverCertPath = path
}

func heartbeatServerCertPath() string {
	if serverCertPath != defaultServerCertPath {
		return serverCertPath
	}
	return shieldpaths.ServerCert()
}

func loadSPKIForHeartbeat() (string, error) {
	path := heartbeatServerCertPath()
	if _, err := os.Stat(path); err == nil {
		spki, err := servercert.SPKISha256FromFile(path)
		if err != nil {
			// Placeholder or partial write before cert install: omit SPKI, same as missing file.
			return "", nil
		}
		return spki, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return "", nil
}

// BuildInitialBody returns the first heartbeat JSON (§10).
func BuildInitialBody() ([]byte, error) {
	spki, err := loadSPKIForHeartbeat()
	if err != nil {
		return nil, err
	}
	if spki != "" {
		return json.Marshal(map[string]any{
			"configEpoch":    0,
			"gostOk":         false,
			"listeningPorts": []int{},
			"spkiSha256":     spki,
		})
	}
	return FirstBody()
}

// InitialPayload is the decoded first heartbeat before alignment.
type InitialPayload struct {
	ConfigEpoch    int    `json:"configEpoch"`
	GostOk         bool   `json:"gostOk"`
	ListeningPorts []int  `json:"listeningPorts"`
	SpkiSha256     string `json:"spkiSha256"`
}

// ParseInitialPayload decodes a first heartbeat body for tests.
func ParseInitialPayload(raw []byte) (InitialPayload, error) {
	var p InitialPayload
	err := json.Unmarshal(raw, &p)
	return p, err
}
