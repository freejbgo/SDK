package httpapi

import (
	"bytes"
	"encoding/json"
	"strings"
)

type jsonStringField struct {
	present bool
	isNull  bool
	value   string
	invalid bool
}

func decodeJSONStringField(raw json.RawMessage) jsonStringField {
	if raw == nil {
		return jsonStringField{}
	}
	if bytes.Equal(raw, []byte("null")) {
		return jsonStringField{present: true, isNull: true}
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return jsonStringField{present: true, invalid: true}
	}
	return jsonStringField{present: true, value: s}
}

// resolveSecondAddrPair applies §9.9 rules for optional dialAddr6/egressIp6.
// Returns invalidBody true when the pair must be rejected with 400.
func resolveSecondAddrPair(dial6Raw, egress6Raw json.RawMessage) (dialAddr6SQL, egressIP6SQL interface{}, invalidBody bool) {
	dial6 := decodeJSONStringField(dial6Raw)
	egress6 := decodeJSONStringField(egress6Raw)
	if dial6.invalid || egress6.invalid {
		return nil, nil, true
	}
	if dial6.isNull || egress6.isNull {
		return nil, nil, true
	}
	if dial6.present != egress6.present {
		return nil, nil, true
	}
	if !dial6.present {
		return nil, nil, false
	}
	d6 := strings.TrimSpace(dial6.value)
	e6 := strings.TrimSpace(egress6.value)
	if d6 == "" && e6 == "" {
		return nil, nil, false
	}
	if (d6 == "" && e6 != "") || (d6 != "" && e6 == "") {
		return nil, nil, true
	}
	return d6, e6, false
}
