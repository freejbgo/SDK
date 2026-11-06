package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupHeartbeatNode(t *testing.T, nodeName string) (*pgxpool.Pool, string, string, string, string) {
	t.Helper()
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, nodeName, nodeName+".example")
	nodeID := mustNodeIDByName(t, pool, context.Background(), nodeName)
	return pool, srvURL, opToken, secret, nodeID
}

func validHeartbeatExcept(t *testing.T, mutate func(m map[string]any)) []byte {
	t.Helper()
	m := map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{testNodePortA},
		"spkiSha256":     "",
	}
	if mutate != nil {
		mutate(m)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return raw
}

func assertHeartbeatBadRequestNodeUnchanged(t *testing.T, pool *pgxpool.Pool, ctx context.Context, srvURL, opToken, secret, nodeID string, body []byte) {
	t.Helper()
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, opToken, nodeID)
	var gostBefore bool
	var portsBefore []int
	if err := pool.QueryRow(ctx, `SELECT gost_ok, listen_ports FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&gostBefore, &portsBefore); err != nil {
		t.Fatalf("row before: %v", err)
	}

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, opToken, nodeID)
	var gostAfter bool
	var portsAfter []int
	if err := pool.QueryRow(ctx, `SELECT gost_ok, listen_ports FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&gostAfter, &portsAfter); err != nil {
		t.Fatalf("row after: %v", err)
	}
	if gostAfter != gostBefore || len(portsAfter) != len(portsBefore) {
		t.Fatalf("node row changed: gost %v->%v ports %v->%v", gostBefore, gostAfter, portsBefore, portsAfter)
	}
}

func TestNodeHeartbeatInvalidGostOkTypesP468(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p468")
	ctx := context.Background()

	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"string", func(m map[string]any) { m["gostOk"] = "true" }},
		{"number", func(m map[string]any) { m["gostOk"] = 1 }},
		{"null", func(m map[string]any) { m["gostOk"] = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, validHeartbeatExcept(t, tc.mutate))
		})
	}
}

func TestNodeHeartbeatConfigEpochFloatP469(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p469")
	ctx := context.Background()
	body := []byte(fmt.Sprintf(`{"configEpoch":1.5,"gostOk":true,"listeningPorts":[%d],"spkiSha256":""}`, testNodePortA))
	assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, body)
}

func TestNodeHeartbeatListeningPortFloatElementP470(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p470")
	ctx := context.Background()
	body := []byte(fmt.Sprintf(`{"configEpoch":1,"gostOk":true,"listeningPorts":[%.1f],"spkiSha256":""}`, float64(testNodePortA)+0.5))
	assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, body)
}

func TestNodeHeartbeatListeningPortsNullP471(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p471")
	ctx := context.Background()
	body := []byte(`{"configEpoch":1,"gostOk":true,"listeningPorts":null,"spkiSha256":""}`)
	assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, body)
}

func TestNodeHeartbeatEmptyListeningPortsP472(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p472")
	ctx := context.Background()

	body := validHeartbeatExcept(t, func(m map[string]any) { m["listeningPorts"] = []int{} })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var ports []int
	var hbValid bool
	if err := pool.QueryRow(ctx, `SELECT listen_ports, last_heartbeat_at IS NOT NULL FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&ports, &hbValid); err != nil {
		t.Fatalf("row: %v", err)
	}
	if !hbValid {
		t.Fatal("last_heartbeat_at not updated")
	}
	if len(ports) != 0 {
		t.Fatalf("listen_ports: %v", ports)
	}

	listRaw, status := getOperatorNodes(t, srvURL, opToken)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			ID          string `json:"id"`
			ListenPorts []int  `json:"listenPorts"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listRaw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.ID != nodeID {
			continue
		}
		if item.ListenPorts == nil || len(item.ListenPorts) != 0 {
			t.Fatalf("list listenPorts: %v", item.ListenPorts)
		}
		return
	}
	t.Fatal("node missing from list")
}

func TestNodeHeartbeatMissingRequiredFieldP473(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p473")
	ctx := context.Background()

	full := map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{testNodePortA},
		"spkiSha256":     "",
	}
	for _, omit := range []string{"configEpoch", "gostOk", "listeningPorts", "spkiSha256"} {
		t.Run(omit, func(t *testing.T) {
			m := copyMap(full)
			delete(m, omit)
			body, err := json.Marshal(m)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, body)
		})
	}
}

func copyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func TestNodeHeartbeatSPKILength63P474(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p474")
	ctx := context.Background()
	body := validHeartbeatExcept(t, func(m map[string]any) {
		m["spkiSha256"] = strings.Repeat("a", 63)
	})
	assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, body)
}

func TestNodeHeartbeatSPKINonHexP475(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p475")
	ctx := context.Background()
	body := validHeartbeatExcept(t, func(m map[string]any) {
		m["spkiSha256"] = strings.Repeat("g", 64)
	})
	assertHeartbeatBadRequestNodeUnchanged(t, pool, ctx, srvURL, opToken, secret, nodeID, body)
}

func TestNodeHeartbeatSPKIWhitespaceOnlyTrustedP476(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p476")
	ctx := context.Background()
	spki := strings.Repeat("a", 64)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, spki, nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = "   " })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var stored string
	var trusted bool
	var hbValid bool
	if err := pool.QueryRow(ctx, `SELECT spki_sha256, trusted, last_heartbeat_at IS NOT NULL FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&stored, &trusted, &hbValid); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != spki || !trusted || !hbValid {
		t.Fatalf("spki=%q trusted=%v hb=%v", stored, trusted, hbValid)
	}

	listRaw, _ := getOperatorNodes(t, srvURL, opToken)
	var list struct {
		Items []struct {
			ID              string          `json:"id"`
			SpkiSha256      string          `json:"spkiSha256"`
			Trusted         bool            `json:"trusted"`
			LastHeartbeatAt json.RawMessage `json:"lastHeartbeatAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listRaw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.ID != nodeID {
			continue
		}
		if item.SpkiSha256 != spki || !item.Trusted || string(item.LastHeartbeatAt) == "null" {
			t.Fatalf("list item: %+v", item)
		}
		return
	}
	t.Fatal("node missing from list")
}

func TestNodeHeartbeatListenPortsStoredSortedP477(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p477")
	ctx := context.Background()

	body := validHeartbeatExcept(t, func(m map[string]any) {
		m["listeningPorts"] = []int{testNodePortB, testNodePortA, testNodePortA}
	})
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	want := []int{testNodePortA, testNodePortB}
	var ports []int
	if err := pool.QueryRow(ctx, `SELECT listen_ports FROM access_nodes WHERE id = $1`, nodeID).Scan(&ports); err != nil {
		t.Fatalf("row: %v", err)
	}
	if len(ports) != 2 || ports[0] != want[0] || ports[1] != want[1] {
		t.Fatalf("db listen_ports: %v want %v", ports, want)
	}

	listRaw, _ := getOperatorNodes(t, srvURL, opToken)
	var list struct {
		Items []struct {
			ID          string `json:"id"`
			ListenPorts []int  `json:"listenPorts"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listRaw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.ID != nodeID {
			continue
		}
		if len(item.ListenPorts) != 2 || item.ListenPorts[0] != want[0] || item.ListenPorts[1] != want[1] {
			t.Fatalf("list listenPorts: %v want %v", item.ListenPorts, want)
		}
		return
	}
	t.Fatal("node missing from list")
}
