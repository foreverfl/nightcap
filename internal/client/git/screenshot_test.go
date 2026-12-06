package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPushScreenshotKeepsEarlierScreenshotsOnTheBranch(t *testing.T) {
	repo := oneRepoWithOrigin(t)
	screenshotPath := filepath.Join(t.TempDir(), "test-finished-1.png")
	if err := os.WriteFile(screenshotPath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, fileInScreensBranch := range []string{"blog-v2/first/1.png", "blog-v2/first/2.png"} {
		if _, err := PushScreenshot(repo, screenshotPath, fileInScreensBranch); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := runGit(repo, "fetch", "-q", "origin", ScreensBranch); err != nil {
		t.Fatal(err)
	}
	filesInScreensBranch, err := runGit(repo, "ls-tree", "-r", "--name-only", "FETCH_HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{"blog-v2/first/1.png", "blog-v2/first/2.png"}, "\n")
	if strings.TrimSpace(filesInScreensBranch) != want {
		t.Fatalf("got %q, want %q", filesInScreensBranch, want)
	}
}

func TestPushScreenshotReturnsTheCommitNowOnOrigin(t *testing.T) {
	repo := oneRepoWithOrigin(t)
	screenshotPath := filepath.Join(t.TempDir(), "test-finished-1.png")
	if err := os.WriteFile(screenshotPath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	pushedCommit, err := PushScreenshot(repo, screenshotPath, "blog-v2/first/1.png")
	if err != nil {
		t.Fatal(err)
	}
	screensBranchLine, err := runGit(repo, "ls-remote", "--heads", "origin", "refs/heads/"+ScreensBranch)
	if err != nil {
		t.Fatal(err)
	}
	if originCommit, _, _ := strings.Cut(screensBranchLine, "\t"); originCommit != pushedCommit {
		t.Fatalf("got %q, want origin's %s commit %q", pushedCommit, ScreensBranch, originCommit)
	}
}
