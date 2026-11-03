package align

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"os"
	"strconv"

	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/shieldpaths"
)

func ruleServiceMatchesDesired(existing gostapi.ParsedRuleService, d heartbeat.DesiredService) (bool, error) {
	originAddr := net.JoinHostPort(d.OriginHost, strconv.Itoa(d.OriginPort))
	wantAddr := ":" + strconv.Itoa(d.ListenPort)
	wantCA := shieldpaths.ClientCAPath(d.InstanceID)
	if existing.Addr != wantAddr ||
		existing.OriginAddr != originAddr ||
		existing.CertFile != shieldpaths.ServerCert() ||
		existing.KeyFile != shieldpaths.ServerKey() ||
		existing.CAFile != wantCA {
		return false, nil
	}
	wantHash := sha256Hex([]byte(d.ClientCaPem))
	gotHash, err := fileContentSHA256Hex(existing.CAFile)
	if err != nil {
		return false, err
	}
	return wantHash == gotHash, nil
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func fileContentSHA256Hex(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
