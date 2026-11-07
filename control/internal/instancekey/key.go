// Package instancekey formats and validates SDK instance API keys.
package instancekey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const plainPrefix = "sk_"
const secretBytes = 32

// GeneratePlaintext returns a new instance key: sk_ + 64 lowercase hex digits.
func GeneratePlaintext() (string, error) {
	var raw [secretBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return plainPrefix + hex.EncodeToString(raw[:]), nil
}

func HashPlaintext(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func KeyPrefix(plain string) string {
	if len(plain) < 11 {
		return plain
	}
	return plain[:11]
}

// Generate returns plaintext, SHA-256 hex hash, and 11-character prefix.
func Generate() (plain, hash, prefix string, err error) {
	plain, err = GeneratePlaintext()
	if err != nil {
		return "", "", "", err
	}
	hash = HashPlaintext(plain)
	prefix = KeyPrefix(plain)
	if len(prefix) != 11 {
		return "", "", "", fmt.Errorf("unexpected key length")
	}
	return plain, hash, prefix, nil
}
