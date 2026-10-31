package agent_test

import "net/http"

func writeHeartbeatOK(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func writeEmptyHeartbeatOK(w http.ResponseWriter) {
	writeHeartbeatOK(w, []byte(`{"configEpoch":0,"services":[]}`))
}
