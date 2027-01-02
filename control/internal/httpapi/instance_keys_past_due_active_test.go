package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestPostInstanceKeyPastDueActiveRejected(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"key-past-due"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Now().UTC().Add(-2 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = $2 WHERE id = $1`, created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	assertAPIError(t, resp, http.StatusConflict, "instance_expired")
}