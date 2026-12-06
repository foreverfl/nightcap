package run

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"nightcap/internal/client/git"
	"nightcap/internal/client/pr"
	"nightcap/internal/rule/verdict"
	"nightcap/internal/store/plan"
	"nightcap/internal/ui/indent"
)

// uploadScreenshot pushes the screenshot a green front unit's e2e test left, prints its address and returns it.
// It returns "" when there is nothing to push or the push failed; a failure is only printed, so a screenshot never stops the night.
func uploadScreenshot(stdout io.Writer, meta plan.Meta, worktreeDir, slug string, number int, commit plan.Commit) string {
	if commit.Area != "front" || meta.ScreenshotsDir == "" {
		return ""
	}
	screenshotPath, isFound := findScreenshotPath(filepath.Join(worktreeDir, meta.ScreenshotsDir), verdict.WherePaths(commit.Body))
	if !isFound {
		return ""
	}
	fileInScreensBranch := fmt.Sprintf("%s/%s/%d.png", filepath.Base(meta.Repo), slug, number)
	ownerRepo, err := pr.RepoName(meta.Repo)
	if err == nil {
		err = git.PushScreenshot(meta.Repo, screenshotPath, fileInScreensBranch)
	}
	if err != nil {
		indent.Fprintf(stdout, 1, "screenshot: skipped (%v)\n", err)
		return ""
	}
	screenshotURL := fmt.Sprintf("https://github.com/%s/blob/%s/%s?raw=true", strings.TrimSpace(ownerRepo), git.ScreensBranch, fileInScreensBranch)
	indent.Fprintf(stdout, 1, "screenshot  %s\n", screenshotURL)
	return screenshotURL
}

// findScreenshotPath returns the last screenshot Playwright took for a spec file on the WHERE line.
// web/e2e/home.spec.ts → <screenshotsDir>/home-*/test-finished-1.png; isFound is false when no spec on WHERE left one.
func findScreenshotPath(screenshotsDir string, wherePaths []string) (screenshotPath string, isFound bool) {
	for _, wherePath := range wherePaths {
		specName, isSpec := strings.CutSuffix(filepath.Base(wherePath), ".spec.ts")
		if !isSpec {
			continue
		}
		screenshotPaths, _ := filepath.Glob(filepath.Join(screenshotsDir, specName+"-*", "test-finished-1.png"))
		if len(screenshotPaths) > 0 {
			return screenshotPaths[0], true
		}
	}
	return "", false
}
