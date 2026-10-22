package httpapi

import (
	"net/http"

	"shield/control/internal/session"
)

func bearerConsoleToken(w http.ResponseWriter, header string) (string, bool) {
	token, ok := session.BearerToken(header)
	if !ok || token == "" || !session.ValidConsoleToken(token) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return "", false
	}
	return token, true
}
