package nodehost

import (
	"strings"

	"github.com/google/uuid"
)

const internalHostSuffix = ".shield.internal"

// GenerateInternal builds a unique TLS hostname for a new node (no public DNS required).
func GenerateInternal(nodeID uuid.UUID) (string, error) {
	compact := strings.ToLower(strings.ReplaceAll(nodeID.String(), "-", ""))
	label := "n-" + compact[:16]
	host := label + internalHostSuffix
	return normalizeHostname(host)
}