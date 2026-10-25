package httpapi_test

import (
	"context"
	"net/http"
	"testing"
)

func TestGetInstanceKeysOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "keys-get-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "keys-host")

	resp := getInstanceKeys(t, srvURL, opToken, instanceID)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")
}
