package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPushScreenKeepsEarlierPicturesOnTheBranch(t *testing.T) {
	repo := oneRepoWithOrigin(t)
	picturePath := filepath.Join(t.TempDir(), "test-finished-1.png")
	if err := os.WriteFile(picturePath, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, branchPath := range []string{"blog-v2/first/1.png", "blog-v2/first/2.png"} {
		if err := PushScreen(repo, picturePath, branchPath); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := runGit(repo, "fetch", "-q", "origin", ScreensBranch); err != nil {
		t.Fatal(err)
	}
	files, err := runGit(repo, "ls-tree", "-r", "--name-only", "FETCH_HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{"blog-v2/first/1.png", "blog-v2/first/2.png"}, "\n")
	if strings.TrimSpace(files) != want {
		t.Fatalf("got %q, want %q", files, want)
	}
}
