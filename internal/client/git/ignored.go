package git

import (
	"os"
	"path/filepath"
	"strings"
)

// CopyIgnoredFiles copies each file git ignores in repo to the same path under copyDir, overwriting the last copy.
// A folder ignored as a whole, such as "web/node_modules/", is skipped; the copies are readable by the owner only, as most hold secrets.
func CopyIgnoredFiles(repo, copyDir string) error {
	ignoredOutput, err := runGit(repo, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return err
	}
	for ignoredPath := range strings.SplitSeq(ignoredOutput, "\x00") {
		if ignoredPath == "" || strings.HasSuffix(ignoredPath, "/") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(repo, ignoredPath))
		if err != nil {
			return err
		}
		copyPath := filepath.Join(copyDir, ignoredPath)
		if err := os.MkdirAll(filepath.Dir(copyPath), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(copyPath, content, 0o600); err != nil {
			return err
		}
	}
	return nil
}
