package httpapi_test

import (
	"context"
	"net/http"
	"testing"
)

func TestEnableInstanceOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "enable-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "enable-me")

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2::timestamptz WHERE id = $1", instanceID, future); err != nil {
		t.Fatalf("disable: %v", err)
	}

	resp := postEnableInstance(t, srvURL, opToken, instanceID)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")

	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", instanceID).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "disabled" {
		t.Fatalf("status: %q", status)
	}
}
