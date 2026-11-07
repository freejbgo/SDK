package httpapi_test

import (
	"context"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"shield/control/internal/httpapi"
	"shield/testwait"
)

func TestNodeHeartbeatSkipsWriteWhenNewerWaitingP486(t *testing.T) {
	t.Cleanup(func() {
		httpapi.NodeHeartbeatTestAfterLock = nil
		httpapi.NodeHeartbeatTestBeforeWrite = nil
	})

	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p486")
	ctx := context.Background()

	unblockFirst := make(chan struct{})
	firstAtWrite := make(chan struct{})
	var once sync.Once

	httpapi.NodeHeartbeatTestBeforeWrite = func(id uuid.UUID) {
		if id.String() != nodeID {
			return
		}
		once.Do(func() { close(firstAtWrite) })
		<-unblockFirst
	}

	go func() {
		body := validHeartbeatExcept(t, func(m map[string]any) {
			m["gostOk"] = true
			m["listeningPorts"] = []int{testNodePortA}
		})
		resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("first status: %d", resp.StatusCode)
		}
	}()

	testwait.WaitForStarted(t, firstAtWrite, 3*time.Second, "first heartbeat did not reach write")

	secondStarted := make(chan struct{})
	secondDone := make(chan struct{})
	go func() {
		close(secondStarted)
		body := validHeartbeatExcept(t, func(m map[string]any) {
			m["gostOk"] = false
			m["listeningPorts"] = []int{testNodePortB}
		})
		resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("second status: %d", resp.StatusCode)
		}
		close(secondDone)
	}()

	testwait.WaitForStarted(t, secondStarted, 3*time.Second, "second heartbeat goroutine")
	close(unblockFirst)

	testwait.WaitForStarted(t, secondDone, 3*time.Second, "second heartbeat did not finish")

	var gost bool
	var ports []int
	if err := pool.QueryRow(ctx, `SELECT gost_ok, listen_ports FROM access_nodes WHERE id = $1`, nodeID).
		Scan(&gost, &ports); err != nil {
		t.Fatalf("final row: %v", err)
	}
	if gost || len(ports) != 1 || ports[0] != testNodePortB {
		t.Fatalf("final state: gost=%v ports=%v", gost, ports)
	}
}

func TestNodeHeartbeatWrongSecretReturns401WhileRowLockedP487(t *testing.T) {
	pool, srvURL, _, secret, nodeID := setupHeartbeatNode(t, "node-p487")
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var locked int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE id = $1 FOR UPDATE`, nodeID).Scan(&locked); err != nil {
		t.Fatalf("lock: %v", err)
	}

	validStarted := make(chan struct{})
	validDone := make(chan struct{})
	go func() {
		close(validStarted)
		resp := postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
		resp.Body.Close()
		close(validDone)
	}()

	testwait.WaitForStarted(t, validStarted, 3*time.Second, "valid heartbeat goroutine")

	start := time.Now()
	resp := postNodeHeartbeat(t, srvURL, secret+"wrong", "application/json", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	elapsed := time.Since(start)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if elapsed > time.Second {
		t.Fatalf("wrong secret waited too long: %v", elapsed)
	}

	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	testwait.WaitForStarted(t, validDone, 3*time.Second, "valid heartbeat stuck")
}
