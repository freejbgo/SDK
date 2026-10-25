package httpapi_test

import (
	"context"
	"net/http"
	"testing"
)

func TestDeleteInstanceOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "delete-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "delete-me")

	resp := deleteInstanceByID(t, srvURL, opToken, instanceID)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", instanceID).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("instance rows: %d", count)
	}
}
