package httpapi

import (
	"errors"
	"io"
	"net/http"
)

// §8: JSON write APIs cap request bodies at 1 MiB.
const maxAPIBodyBytes = 1 << 20

// Large IP access lists may exceed the default JSON cap; still bounded for DoS safety.
const maxIPAccessBodyBytes = 16 << 20

var errRequestBodyTooLarge = errors.New("body too large")

func limitRequestBody(w http.ResponseWriter, body io.ReadCloser) io.ReadCloser {
	return http.MaxBytesReader(w, body, maxAPIBodyBytes)
}

func limitIPAccessRequestBody(w http.ResponseWriter, body io.ReadCloser) io.ReadCloser {
	return http.MaxBytesReader(w, body, maxIPAccessBodyBytes)
}

func writeBodyTooLargeIfNeeded(w http.ResponseWriter, err error) bool {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		writeJSONError(w, http.StatusRequestEntityTooLarge, "body_too_large", "body too large")
		return true
	}
	return false
}

func isRequestBodyTooLarge(err error) bool {
	return errors.Is(err, errRequestBodyTooLarge)
}
