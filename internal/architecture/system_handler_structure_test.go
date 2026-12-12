package architecture

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSelfUpdateCodeStaysRemoved(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	for _, relative := range []string{
		"internal/http/handlers/admin/admin_system.go",
		"internal/platform/http/system/admin_handler.go",
		"internal/platform/http/system/update_handler.go",
		"internal/selfupdate/manager.go",
		"internal/version/release.go",
	} {
		path := filepath.Join(repositoryRoot, filepath.FromSlash(relative))
		if _, err := os.Stat(path); err == nil {
			t.Errorf("removed update code still exists: %s", relative)
		} else if !os.IsNotExist(err) {
			t.Errorf("stat %s: %v", relative, err)
		}
	}
}
