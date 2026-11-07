// Package apipassword generates the gost local API password for each child start.
package apipassword

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// Generate returns a 32-character lowercase hex API password for gost.
func Generate() (string, error) {
	if generateHook != nil {
		return generateHook()
	}
	if v, ok := generateFromTestEnv(); ok {
		return v, nil
	}
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	out := hex.EncodeToString(b[:])
	if len(out) != 32 {
		return "", fmt.Errorf("unexpected password length")
	}
	return out, nil
}
