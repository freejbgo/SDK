package clientca

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"shield/node-agent/internal/shieldpaths"
)

var instanceIDFileRe = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.crt$`)

// RemoveOrphans deletes <instanceUUID>.crt files not listed in keepInstanceIDs.
func RemoveOrphans(keepInstanceIDs map[string]struct{}) error {
	dir := shieldpaths.ClientCADir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !instanceIDFileRe.MatchString(name) {
			continue
		}
		id := strings.TrimSuffix(name, ".crt")
		if _, ok := keepInstanceIDs[id]; ok {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
