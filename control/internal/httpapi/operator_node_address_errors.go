package httpapi

import (
	"errors"
	"net/http"

	"shield/control/internal/nodedial"
)

func writeNodeAddressParseError(w http.ResponseWriter, err error) {
	if errors.Is(err, nodedial.ErrAddressLimit) {
		writeJSONError(w, http.StatusBadRequest, "address_limit", "address limit exceeded")
		return
	}
	writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
}