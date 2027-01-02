package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestPostRulePastDueActiveRejected(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"past-due-rules"}`))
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

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(`{"name":"x","localPort":16100,"originHost":"203.0.113.10","originPort":7000}`))
	assertAPIError(t, resp, http.StatusConflict, "instance_expired")
}