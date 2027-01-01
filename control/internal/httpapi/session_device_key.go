package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// sessionDeviceKey identifies one player device for device_limit (distinct active keys per instance).
// deviceID is optional; when empty the client IP after proxy normalization is used.
func sessionDeviceKey(platform, clientIP, deviceID string) string {
	p := strings.ToLower(strings.TrimSpace(platform))
	ip := strings.TrimSpace(clientIP)
	id := strings.TrimSpace(deviceID)
	part := id
	if part == "" {
		part = ip
	}
	sum := sha256.Sum256([]byte(p + "\n" + part))
	return hex.EncodeToString(sum[:])
}