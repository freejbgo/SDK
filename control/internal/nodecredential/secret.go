// Package nodecredential validates node shared secrets for heartbeats.
package nodecredential

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const plainPrefix = "nk_"
const secretBytes = 32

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

func Generate() (plain, hash string, err error) {
	plain, err = GeneratePlaintext()
	if err != nil {
		return "", "", err
	}
	if len(plain) != 67 {
		return "", "", fmt.Errorf("unexpected secret length")
	}
	return plain, HashPlaintext(plain), nil
}
