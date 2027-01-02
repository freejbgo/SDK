package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestGetInstanceDisplayStatusPastDueActive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"display-status"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Now().UTC().Add(-time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = $2 WHERE id = $1`, created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	get := getInstanceByID(t, srvURL, token, created.ID)
	defer get.Body.Close()
	if get.StatusCode != http.StatusOK {
		t.Fatalf("get: %d", get.StatusCode)
	}
	var body struct {
		Status        string `json:"status"`
		DisplayStatus string `json:"displayStatus"`
	}
	if err := json.NewDecoder(get.Body).Decode(&body); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if body.Status != "active" {
		t.Fatalf("status: %q", body.Status)
	}
	if body.DisplayStatus != "expired" {
		t.Fatalf("displayStatus: %q", body.DisplayStatus)
	}
}