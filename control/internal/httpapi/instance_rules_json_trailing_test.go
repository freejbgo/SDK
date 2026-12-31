package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestJSONDecoderHasTrailing(t *testing.T) {
	decodeFirst := func(raw string) *json.Decoder {
		t.Helper()
		dec := json.NewDecoder(strings.NewReader(raw))
		var body map[string]any
		if err := dec.Decode(&body); err != nil {
			t.Fatalf("first decode %q: %v", raw, err)
		}
		return dec
	}

	if jsonDecoderHasTrailing(decodeFirst(`{"name":"11","localPort":17000,"originHost":"111.11.1.11","originPort":7000}`)) {
		t.Fatal("single JSON object must not count as trailing")
	}
	if jsonDecoderHasTrailing(decodeFirst("{\"name\":\"11\"}\n")) {
		t.Fatal("trailing newline must not count as trailing JSON")
	}
	if !jsonDecoderHasTrailing(decodeFirst(`{"name":"11"}{"x":1}`)) {
		t.Fatal("second JSON value must count as trailing")
	}
	if !jsonDecoderHasTrailing(decodeFirst(`{"name":"11"} trailing`)) {
		t.Fatal("trailing junk must count as trailing")
	}
}
