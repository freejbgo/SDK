package httpapi_test

import (
	"context"
	"net/http"
	"testing"
)

func TestGetInstanceRulesOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "rules-get-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "rules-get")

	resp := getInstanceRules(t, srvURL, opToken, instanceID)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")
}
