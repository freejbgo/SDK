package httpapi_test

import (
	"net/http"
	"testing"
)

func TestGetInstancesOperatorForbidden(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServer(t)

	resp := listInstances(t, srvURL, opToken, "")
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")
}
