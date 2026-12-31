package agent_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/align"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
	"shield/testwait"
)

func TestRunAlignSkipsGostMutationsWhenDesiredExceeds64P668(t *testing.T) {
	if align.MaxGlobalRules > 500 {
		t.Skip("exceed-limit covered by align.TestApplyRejectsWhenDesiredExceedsMaxGlobalRules")
	}
	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	if err := os.MkdirAll(caDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		filepath.Join(dir, "server.crt"),
		filepath.Join(dir, "server.key"),
	} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", filepath.Join(dir, "server.crt"))
	t.Setenv("SHIELD_SERVER_KEY", filepath.Join(dir, "server.key"))

	postCountPath := filepath.Join(dir, "post.count")
	putCountPath := filepath.Join(dir, "put.count")
	deleteCountPath := filepath.Join(dir, "delete.count")
	t.Setenv("SHIELD_GOST_POST_COUNT_FILE", postCountPath)
	t.Setenv("SHIELD_GOST_PUT_COUNT_FILE", putCountPath)
	t.Setenv("SHIELD_GOST_DELETE_COUNT_FILE", deleteCountPath)

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	originPort := freePort(t)
	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services":    desiredServiceEntries(t, align.MaxGlobalRules+1, originPort),
	})
	var heartbeats atomic.Uint32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heartbeats.Add(1)
		_, _ = io.ReadAll(r.Body)
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stub.URL,
				NodeID:     "00000000-0000-4000-8000-000000000001",
				SecretFile: secretPath,
			},
			GostBin:           fakeGost,
			WorkDir:           dir,
			Shutdown:          stop,
			HeartbeatInterval: 200 * time.Millisecond,
		})
	}()

	waitForAlignSettled(t, &heartbeats, 2, 10*time.Second)
	close(stop)
	waitAgentShutdownDone(t, done, agentShutdownTimeout)

	testwait.PollUntil(t, 3*time.Second, "gost API counts 0", func() bool {
		for _, p := range []string{postCountPath, putCountPath, deleteCountPath} {
			n, err := tryReadCountFile(p)
			if err != nil || n != 0 {
				return false
			}
		}
		return true
	})
}

func desiredServiceEntries(t *testing.T, n int, originPort int) []map[string]any {
	t.Helper()
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	ports := distinctFreePorts(t, n)
	out := make([]map[string]any, n)
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("00000000-0000-4000-8000-%012d", i)
		out[i-1] = map[string]any{
			"name":        "rule-" + id,
			"listenPort":  ports[i-1],
			"originHost":  "127.0.0.1",
			"originPort":  originPort,
			"instanceId":  id,
			"clientCaPem": caPem,
		}
	}
	return out
}
