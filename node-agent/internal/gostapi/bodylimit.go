package gostapi

import (
	"fmt"
	"io"
)

// maxGostAPIBodyBytes mirrors control §8 JSON caps (local gost API).
const maxGostAPIBodyBytes = 1 << 20

func readLimitedBody(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxGostAPIBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxGostAPIBodyBytes {
		return nil, fmt.Errorf("gost API response too large")
	}
	return raw, nil
}

func drainLimitedBody(r io.ReadCloser) {
	_, _ = io.CopyN(io.Discard, r, maxGostAPIBodyBytes)
}
