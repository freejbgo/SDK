package heartbeat

import (
	"encoding/json"
	"os"

	"shield/node-agent/internal/servercert"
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

// BuildInitialBody returns the first heartbeat JSON (§10).
func BuildInitialBody() ([]byte, error) {
	if _, err := os.Stat(serverCertPath); err == nil {
		spki, err := servercert.SPKISha256FromFile(serverCertPath)
		if err != nil {
			return nil, err
		}
		return json.Marshal(map[string]any{
			"configEpoch":    0,
			"gostOk":         false,
			"listeningPorts": []int{},
			"spkiSha256":     spki,
		})
	} else if !os.IsNotExist(err) {
		return nil, err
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
