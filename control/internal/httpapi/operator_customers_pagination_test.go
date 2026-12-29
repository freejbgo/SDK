package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestOperatorCustomersListPaginated(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	for i := 0; i < 3; i++ {
		_ = registerCustomer(t, srvURL, fmt.Sprintf("cust-page-%d@example.com", i))
	}

	if _, err := pool.Exec(context.Background(), "UPDATE system_settings SET page_size = 2 WHERE id = 1"); err != nil {
		t.Fatalf("page_size: %v", err)
	}

	raw1, status := getOperatorCustomers(t, srvURL, opToken, "")
	if status != http.StatusOK {
		t.Fatalf("page1 status: %d", status)
	}
	var page1 struct {
		Items      []struct{ Email string `json:"email"` } `json:"items"`
		NextCursor string                               `json:"nextCursor"`
	}
	if err := json.Unmarshal(raw1, &page1); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(page1.Items) != 2 || page1.NextCursor == "" {
		t.Fatalf("page1: %+v", page1)
	}

	raw2, status := getOperatorCustomers(t, srvURL, opToken, page1.NextCursor)
	if status != http.StatusOK {
		t.Fatalf("page2 status: %d", status)
	}
	var page2 struct {
		Items      []struct{ Email string `json:"email"` } `json:"items"`
		NextCursor string                               `json:"nextCursor"`
	}
	if err := json.Unmarshal(raw2, &page2); err != nil {
		t.Fatalf("decode2: %v", err)
	}
	if len(page2.Items) != 1 || page2.NextCursor != "" {
		t.Fatalf("page2: %+v", page2)
	}
}