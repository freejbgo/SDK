package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestListInstancesLimitAboveTotalReturnsEmptyNextCursor(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET page_size = 10 WHERE id = 1"); err != nil {
		t.Fatalf("page_size: %v", err)
	}

	for i := 0; i < 21; i++ {
		resp := postInstance(t, srvURL, token, []byte(fmt.Sprintf(`{"name":"inst-%02d"}`, i)))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: %d", i, resp.StatusCode)
		}
	}

	list := listInstances(t, srvURL, token, "limit=100")
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", list.StatusCode)
	}
	n, next, _ := decodeInstanceList(t, list)
	if n != 21 {
		t.Fatalf("items: %d", n)
	}
	if next != "" {
		t.Fatalf("nextCursor: %q", next)
	}
}
