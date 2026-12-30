package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetOperatorInstancesRulesNeverNullInJSON(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServer(t)

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"no_rules_op","email":"no-rules-op@example.com","password":"secret-12"}`)))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer regResp.Body.Close()
	var regOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(regResp.Body).Decode(&regOut); err != nil {
		t.Fatalf("decode reg: %v", err)
	}

	create := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"bare"}`))
	defer create.Body.Close()
	if create.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(create.Body)
		t.Fatalf("create status: %d body=%s", create.StatusCode, raw)
	}

	list := getOperatorInstances(t, srvURL, opToken)
	defer list.Body.Close()
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", list.StatusCode, raw)
	}
	if strings.Contains(string(raw), `"rules":null`) {
		t.Fatalf("rules must not be JSON null: %s", raw)
	}

	var out struct {
		Items []struct {
			Rules []struct{} `json:"rules"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].Rules == nil {
		t.Fatalf("rules decoded as nil")
	}
	if len(out.Items[0].Rules) != 0 {
		t.Fatalf("rules: %d", len(out.Items[0].Rules))
	}
}