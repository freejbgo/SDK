package heartbeat

import (
	"encoding/json"
	"os"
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

// BuildInitialBody returns the first heartbeat JSON when the server certificate file is absent.
func BuildInitialBody() ([]byte, error) {
	if _, err := os.Stat(serverCertPath); err == nil {
		return FirstBody()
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
