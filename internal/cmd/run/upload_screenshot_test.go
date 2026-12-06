package run

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindScreenshotPathPicksTheScreenshotOfTheSpecOnWhere(t *testing.T) {
	screenshotsDir := t.TempDir()
	for _, testFolder := range []string{"home-the-Korean-home-page-opens", "github-the-rank-table-shows"} {
		if err := os.MkdirAll(filepath.Join(screenshotsDir, testFolder), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(screenshotsDir, testFolder, "test-finished-1.png"), []byte("png"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	screenshotPath, isFound := findScreenshotPath(screenshotsDir, []string{"web/src/pages/index.astro", "web/e2e/github.spec.ts"})
	want := filepath.Join(screenshotsDir, "github-the-rank-table-shows", "test-finished-1.png")
	if !isFound || screenshotPath != want {
		t.Fatalf("got %q, %v; want %q", screenshotPath, isFound, want)
	}
}

func TestBuildScreenshotURLPointsAtThePushedCommit(t *testing.T) {
	got := buildScreenshotURL("foreverfl/blog-v2\n", "99365d5", "blog-v2/github-rank-delta/2.png")
	want := "https://github.com/foreverfl/blog-v2/blob/99365d5/blog-v2/github-rank-delta/2.png?raw=true"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
