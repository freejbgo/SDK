package httpapi_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"shield/control/internal/nodedial"
)

func TestPostOperatorNodeAddressLimitP860(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServer(t)

	dials := make([]string, nodedial.MaxDialV4+1)
	egress := make([]string, nodedial.MaxDialV4+1)
	for i := range dials {
		dials[i] = fmt.Sprintf("10.0.%d.%d", i/250+1, i%250+1)
		egress[i] = fmt.Sprintf("10.1.%d.%d", i/250+1, i%250+1)
	}
	body, err := json.Marshal(map[string]any{
		"name":       "limit-node",
		"host":       "limit-node.example",
		"dialAddrs":  dials,
		"egressIps":  egress,
		"region":     "cn",
		"isp":        "",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "address_limit" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}