package sdkcore

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

const deviceIDMaxRunes = 64

var (
	deviceIDMu          sync.Mutex
	deviceIDOverride    string
	deviceIDOverrideSet bool
	deviceIDFilePath    string // tests only; empty = default UserConfigDir path
)

var errInvalidDeviceID = errors.New("invalid device id")

func validateDeviceID(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errInvalidDeviceID
	}
	if n := utf8.RuneCountInString(id); n < 1 || n > deviceIDMaxRunes {
		return errInvalidDeviceID
	}
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return errInvalidDeviceID
	}
	return nil
}

// SetDeviceID pins the bootstrap deviceId (optional). Empty id clears the override and uses persisted/generated id.
// Invalid ids return error; Init then returns 170 without posting.
func SetDeviceID(id string) error {
	deviceIDMu.Lock()
	defer deviceIDMu.Unlock()
	id = strings.TrimSpace(id)
	if id == "" {
		deviceIDOverride = ""
		deviceIDOverrideSet = false
		return nil
	}
	if err := validateDeviceID(id); err != nil {
		return err
	}
	deviceIDOverride = id
	deviceIDOverrideSet = true
	return nil
}

func resetDeviceIDTestState() {
	deviceIDMu.Lock()
	deviceIDOverride = ""
	deviceIDOverrideSet = false
	deviceIDFilePath = ""
	deviceIDMu.Unlock()
}

func resolveDeviceIDFilePath() (string, error) {
	deviceIDMu.Lock()
	custom := deviceIDFilePath
	deviceIDMu.Unlock()
	if custom != "" {
		return custom, nil
	}
	if env := strings.TrimSpace(os.Getenv("SHIELD_DEVICE_ID_FILE")); env != "" {
		return env, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "shield", "device_id"), nil
}

func newPersistedDeviceID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func readDeviceIDFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(raw))
	if err := validateDeviceID(id); err != nil {
		return "", err
	}
	return id, nil
}

func writeDeviceIDFile(path, id string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(id), 0o600)
}

// bootstrapDeviceID returns the deviceId field for POST /v1/session, or "" to omit the field.
func bootstrapDeviceID() (string, error) {
	deviceIDMu.Lock()
	if deviceIDOverrideSet {
		id := deviceIDOverride
		deviceIDMu.Unlock()
		if err := validateDeviceID(id); err != nil {
			return "", err
		}
		return id, nil
	}
	deviceIDMu.Unlock()

	if env := strings.TrimSpace(os.Getenv("SHIELD_DEVICE_ID")); env != "" {
		if err := validateDeviceID(env); err != nil {
			return "", err
		}
		return env, nil
	}

	path, err := resolveDeviceIDFilePath()
	if err != nil {
		return newPersistedDeviceID(), nil
	}
	if id, err := readDeviceIDFile(path); err == nil {
		return id, nil
	}
	id := newPersistedDeviceID()
	if id == "" {
		return "", nil
	}
	_ = writeDeviceIDFile(path, id)
	return id, nil
}