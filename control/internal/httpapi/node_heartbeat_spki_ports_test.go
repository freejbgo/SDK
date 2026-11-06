package httpapi_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestNodeHeartbeatListenPortRangeFilterP478(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p478")
	ctx := context.Background()

	body := validHeartbeatExcept(t, func(m map[string]any) {
		m["listeningPorts"] = []int{testListenPortBelowForwardRange, testNodePortA, testListenPortAboveForwardRange, testListenPortAltInForwardRange}
	})
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	want := []int{testNodePortA}
	var ports []int
	if err := pool.QueryRow(ctx, `SELECT listen_ports FROM access_nodes WHERE id = $1`, nodeID).Scan(&ports); err != nil {
		t.Fatalf("row: %v", err)
	}
	if len(ports) != 1 || ports[0] != want[0] {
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
		if len(item.ListenPorts) != 1 || item.ListenPorts[0] != want[0] {
			t.Fatalf("list listenPorts: %v", item.ListenPorts)
		}
		return
	}
	t.Fatal("node missing from list")
}

func TestNodeHeartbeatFirstSPKIWriteP479(t *testing.T) {
	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p479")
	ctx := context.Background()

	var epochBefore int64
	var trustedBefore bool
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT trusted FROM access_nodes WHERE id = $1`, nodeID).Scan(&trustedBefore); err != nil {
		t.Fatalf("trusted: %v", err)
	}

	spki := strings.Repeat("c", 64)
	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = spki })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var stored sql.NullString
	var trustedAfter bool
	var epochAfter int64
	if err := pool.QueryRow(ctx, `SELECT spki_sha256, trusted FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&stored, &trustedAfter); err != nil {
		t.Fatalf("row: %v", err)
	}
	if !stored.Valid || stored.String != spki {
		t.Fatalf("spki: %v", stored)
	}
	if trustedAfter != trustedBefore {
		t.Fatalf("trusted changed: %v -> %v", trustedBefore, trustedAfter)
	}
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed: %d -> %d", epochBefore, epochAfter)
	}
}

func TestNodeHeartbeatSPKIStoresLowercaseP480(t *testing.T) {
	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p480")
	ctx := context.Background()

	upper := strings.ToUpper(strings.Repeat("d", 64))
	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = upper })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var stored sql.NullString
	if err := pool.QueryRow(ctx, `SELECT spki_sha256 FROM access_nodes WHERE id = $1`, nodeID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	want := strings.Repeat("d", 64)
	if !stored.Valid || stored.String != want {
		t.Fatalf("spki: %q want %q", stored.String, want)
	}
}

func TestNodeHeartbeatSPKIChangeUntrustsAndBumpsEpochP481(t *testing.T) {
	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p481")
	ctx := context.Background()

	oldSPKI := strings.Repeat("a", 64)
	newSPKI := strings.Repeat("b", 64)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, oldSPKI, nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var epochBefore int64
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = newSPKI })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var stored string
	var trusted bool
	var epochAfter int64
	if err := pool.QueryRow(ctx, `SELECT spki_sha256, trusted FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&stored, &trusted); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != newSPKI || trusted {
		t.Fatalf("spki=%q trusted=%v", stored, trusted)
	}
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: %d want %d", epochAfter, epochBefore+1)
	}
}

func TestNodeHeartbeatSameSPKIKeepsTrustP482(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p482")
	ctx := context.Background()

	spki := strings.Repeat("a", 64)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, spki, nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var epochBefore int64
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = spki })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var trusted bool
	var hbValid bool
	var epochAfter int64
	if err := pool.QueryRow(ctx, `SELECT trusted, last_heartbeat_at IS NOT NULL FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&trusted, &hbValid); err != nil {
		t.Fatalf("row: %v", err)
	}
	if !trusted || !hbValid {
		t.Fatalf("trusted=%v hb=%v", trusted, hbValid)
	}
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed")
	}
	_ = opToken
}

func TestNodeHeartbeatSPKICaseInsensitiveMatchP483(t *testing.T) {
	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p483")
	ctx := context.Background()

	spki := strings.Repeat("a", 64)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, spki, nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var epochBefore int64
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = strings.ToUpper(spki) })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var stored string
	var trusted bool
	var hbValid bool
	var epochAfter int64
	if err := pool.QueryRow(ctx, `SELECT spki_sha256, trusted, last_heartbeat_at IS NOT NULL FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&stored, &trusted, &hbValid); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != spki || !trusted || !hbValid {
		t.Fatalf("stored=%q trusted=%v hb=%v", stored, trusted, hbValid)
	}
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed")
	}
}

func TestNodeHeartbeatSPKITrimWhitespaceP484(t *testing.T) {
	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p484")
	ctx := context.Background()

	spki := strings.Repeat("a", 64)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, spki, nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var epochBefore int64
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	padded := " " + spki + " "
	body := validHeartbeatExcept(t, func(m map[string]any) { m["spkiSha256"] = padded })
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var stored string
	var trusted bool
	var hbValid bool
	var epochAfter int64
	if err := pool.QueryRow(ctx, `SELECT spki_sha256, trusted, last_heartbeat_at IS NOT NULL FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&stored, &trusted, &hbValid); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != spki || !trusted || !hbValid {
		t.Fatalf("stored=%q trusted=%v hb=%v", stored, trusted, hbValid)
	}
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed")
	}
}

func TestNodeHeartbeatEmptySPKIPreservesStoredP485(t *testing.T) {
	pool, srvURL, opToken, secret, nodeID := setupHeartbeatNode(t, "node-p485")
	ctx := context.Background()

	spki := strings.Repeat("e", 64)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, spki, nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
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
		t.Fatalf("row spki=%q trusted=%v hb=%v", stored, trusted, hbValid)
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
			t.Fatalf("list: %+v", item)
		}
		return
	}
	t.Fatal("node missing from list")
}
