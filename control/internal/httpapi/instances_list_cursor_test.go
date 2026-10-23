package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func decodeInstanceList(t *testing.T, resp *http.Response) (int, string, string) {
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var out struct {
		Items      []json.RawMessage `json:"items"`
		NextCursor *string           `json:"nextCursor"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.NextCursor == nil {
		t.Fatalf("nextCursor missing from body: %s", raw)
	}
	return len(out.Items), *out.NextCursor, string(raw)
}

func TestListInstancesEmptyCursorParamReturnsFirstPage(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"solo"}`))
	create.Body.Close()

	list := listInstances(t, srvURL, token, "cursor=")
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", list.StatusCode)
	}
	n, _, _ := decodeInstanceList(t, list)
	if n != 1 {
		t.Fatalf("items: %d", n)
	}
}

func TestListInstancesFullPageNonEmptyNextCursor(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"only-one"}`))
	create.Body.Close()

	list := listInstances(t, srvURL, token, "limit=1")
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", list.StatusCode)
	}
	n, next, _ := decodeInstanceList(t, list)
	if n != 1 {
		t.Fatalf("items: %d", n)
	}
	if next == "" {
		t.Fatalf("nextCursor empty")
	}
}

func TestListInstancesPartialPageEmptyNextCursor(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	resp := postInstance(t, srvURL, token, []byte(`{"name":"only-one"}`))
	resp.Body.Close()

	list := listInstances(t, srvURL, token, "limit=2")
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", list.StatusCode)
	}
	n, next, _ := decodeInstanceList(t, list)
	if n != 1 {
		t.Fatalf("items: %d", n)
	}
	if next != "" {
		t.Fatalf("nextCursor: %q", next)
	}
}
