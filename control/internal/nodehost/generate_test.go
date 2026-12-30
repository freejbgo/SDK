package nodehost_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"shield/control/internal/nodehost"
)

func TestGenerateInternalHostValid(t *testing.T) {
	id, err := uuid.Parse("550e8400-e29b-41d4-a716-446655440000")
	if err != nil {
		t.Fatal(err)
	}
	host, err := nodehost.GenerateInternal(id)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.HasSuffix(host, ".shield.internal") {
		t.Fatalf("suffix: %q", host)
	}
	if !strings.HasPrefix(host, "n-") {
		t.Fatalf("prefix: %q", host)
	}
}