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
func uploadScreenshot(stdout io.Writer, meta plan.Meta, repoDir, slug string, number int, commit plan.Commit) string {
	if commit.Area != "front" || meta.ScreenshotsDir == "" {
		return ""
	}
	screenshotPath, isFound := findScreenshotPath(filepath.Join(repoDir, meta.ScreenshotsDir), verdict.WherePaths(commit.Body))
	if !isFound {
		return ""
	}
	fileInScreensBranch := fmt.Sprintf("%s/%s/%d.png", filepath.Base(meta.Repo), slug, number)
	ownerRepo, err := pr.RepoName(meta.Repo)
	pushedCommit := ""
	if err == nil {
		pushedCommit, err = git.PushScreenshot(meta.Repo, screenshotPath, fileInScreensBranch)
	}
	if err != nil {
		indent.Fprintf(stdout, 1, "screenshot: skipped (%v)\n", err)
		return ""
	}
	screenshotURL := buildScreenshotURL(ownerRepo, pushedCommit, fileInScreensBranch)
	indent.Fprintf(stdout, 1, "screenshot  %s\n", screenshotURL)
	return screenshotURL
}

// buildScreenshotURL points at the screenshot inside pushedCommit, not the branch, so a rerun that replaces the file gets a new address
// and the browser does not keep showing its cached old picture.
func buildScreenshotURL(ownerRepo, pushedCommit, fileInScreensBranch string) string {
	return fmt.Sprintf("https://github.com/%s/blob/%s/%s?raw=true", strings.TrimSpace(ownerRepo), pushedCommit, fileInScreensBranch)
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
