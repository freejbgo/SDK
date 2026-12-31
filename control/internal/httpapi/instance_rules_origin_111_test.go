package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestPostInstanceRuleAccepts111Origin(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"origin-111"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(
		`{"name":"game","localPort":%d,"originHost":"111.111.111.111","originPort":7000}`,
		testLocalRulePort0,
	)))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}