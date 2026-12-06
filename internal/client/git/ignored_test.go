package git

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCopyIgnoredFilesSkipsAnIgnoredFolder(t *testing.T) {
	repo := oneRepo(t)
	for relativePath, content := range map[string]string{
		".gitignore":        ".env.local\nnode_modules/\n",
		".env.local":        "SECRET=1",
		"node_modules/a.js": "a",
	} {
		fullPath := filepath.Join(repo, relativePath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyDir := t.TempDir()
	if err := CopyIgnoredFiles(repo, copyDir); err != nil {
		t.Fatal(err)
	}
	var copiedFiles []string
	err := filepath.WalkDir(copyDir, func(walkedPath string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			relativePath, _ := filepath.Rel(copyDir, walkedPath)
			copiedFiles = append(copiedFiles, relativePath)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(copiedFiles, []string{".env.local"}) {
		t.Fatalf("got %v, want [.env.local]", copiedFiles)
	}
}
