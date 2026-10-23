package httpapi

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

func parseInstanceListLimit(raw string) (int, error) {
	if raw == "" {
		return 0, errors.New("empty limit")
	}
	if strings.Contains(raw, ".") {
		return 0, errors.New("non-integer limit")
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 100 {
		return 0, errors.New("limit out of range")
	}
	return n, nil
}

func encodeInstanceCursor(createdAt time.Time, id uuid.UUID) string {
	raw := createdAt.UTC().Format(time.RFC3339Nano) + "/" + strings.ToLower(id.String())
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func validateInstanceListCursorParam(encoded string) error {
	if strings.ContainsAny(encoded, "+/=") {
		return errors.New("forbidden cursor character")
	}
	return nil
}

func decodeInstanceCursor(encoded string) (time.Time, uuid.UUID, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	body := string(decoded)
	slash := strings.Index(body, "/")
	if slash <= 0 || slash >= len(body)-1 {
		return time.Time{}, uuid.Nil, errors.New("invalid cursor")
	}
	if strings.Contains(body[slash+1:], "/") {
		return time.Time{}, uuid.Nil, errors.New("invalid cursor")
	}
	parts := []string{body[:slash], body[slash+1:]}
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, errors.New("invalid cursor")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return createdAt, id, nil
}
