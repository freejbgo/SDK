package httpapi

import (
	"errors"
	"net/http"

	"shield/control/internal/session"
)

// writeSessionRedisError maps session store errors for login, register, logout, and password change.
func writeSessionRedisError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, session.ErrNotFound) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return false
	}
	writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
	return false
}
