package httpapi_test

import (
	"context"
	"net/http"
	"testing"
)

func TestDisableInstanceOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "disable-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "disable-me")

	resp := postDisableInstance(t, srvURL, opToken, instanceID)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")

	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", instanceID).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "active" {
		t.Fatalf("status: %q", status)
	}
}
