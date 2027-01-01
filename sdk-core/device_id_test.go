package sdkcore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateDeviceID(t *testing.T) {
	if err := validateDeviceID("emu-01"); err != nil {
		t.Fatal(err)
	}
	if err := validateDeviceID("bad space"); err == nil {
		t.Fatal("space")
	}
}

func TestBootstrapDeviceIDPersisted(t *testing.T) {
	resetDeviceIDTestState()
	dir := t.TempDir()
	path := filepath.Join(dir, "device_id")
	SetDeviceIDFileForTest(t, path)

	id1, err := bootstrapDeviceID()
	if err != nil || id1 == "" {
		t.Fatalf("%q %v", id1, err)
	}
	id2, err := bootstrapDeviceID()
	if err != nil || id2 != id1 {
		t.Fatalf("want stable %q got %q", id1, id2)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != id1 {
		t.Fatalf("file %q id %q", raw, id1)
	}
}

func TestBootstrapDeviceIDOverride(t *testing.T) {
	resetDeviceIDTestState()
	if err := SetDeviceID("my-device-1"); err != nil {
		t.Fatal(err)
	}
	id, err := bootstrapDeviceID()
	if err != nil || id != "my-device-1" {
		t.Fatalf("%q %v", id, err)
	}
}

func TestBootstrapDeviceIDInvalidOverride(t *testing.T) {
	resetDeviceIDTestState()
	if err := SetDeviceID("bad id"); err == nil {
		t.Fatal("expected error")
	}
}