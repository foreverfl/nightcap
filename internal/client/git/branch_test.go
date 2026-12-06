package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// oneRepo makes an empty git repo with one commit on main, the least a branch needs.
func oneRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
	} {
		if output, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	return repo
}

func TestCurrentBranchNamesTheCheckedOutBranch(t *testing.T) {
	repo := oneRepo(t)
	if err := SwitchBranch(repo, "main", "feat/feed"); err != nil {
		t.Fatal(err)
	}
	branch, err := CurrentBranch(repo)
	if err != nil {
		t.Fatal(err)
	}
	if branch != "feat/feed" {
		t.Fatalf("branch = %q, want feat/feed", branch)
	}
}

func TestDeleteBranchDeletesAnUnmergedBranch(t *testing.T) {
	repo := oneRepo(t)
	if err := SwitchBranch(repo, "main", "feat/feed"); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("git", "-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "unmerged").CombinedOutput(); err != nil {
		t.Fatalf("commit: %v\n%s", err, output)
	}
	if err := SwitchBranch(repo, "main", "main"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteBranch(repo, "feat/feed"); err != nil {
		t.Fatal(err)
	}
	if branchExists(repo, "feat/feed") {
		t.Fatal("feat/feed should be gone")
	}
}

func TestRestoreBranchLeavesOnlyTheIgnoredFile(t *testing.T) {
	repo := oneRepo(t)
	for _, step := range []struct{ fileName, content string }{
		{".gitignore", ".env.local\n"},
		{"README.md", "committed"},
	} {
		if err := os.WriteFile(filepath.Join(repo, step.fileName), []byte(step.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "readme"},
		{"switch", "-q", "-c", "feat/feed"},
	} {
		if _, err := runGit(repo, args...); err != nil {
			t.Fatal(err)
		}
	}
	for fileName, content := range map[string]string{
		"README.md":  "half done",
		"new.go":     "package x",
		".env.local": "SECRET=1",
	} {
		if err := os.WriteFile(filepath.Join(repo, fileName), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := RestoreBranch(repo, "main"); err != nil {
		t.Fatal(err)
	}
	if currentBranch, _ := CurrentBranch(repo); currentBranch != "main" {
		t.Fatalf("current branch = %q, want main", currentBranch)
	}
	// "!!" marks an ignored file: README.md went back, new.go is gone, .env.local stayed
	if statusLines, _ := runGit(repo, "status", "--porcelain", "--ignored"); statusLines != "!! .env.local\n" {
		t.Fatalf("status = %q, want only the ignored .env.local", statusLines)
	}
}

func TestSwitchBranchCreatesTheBranchInTheRepoFolder(t *testing.T) {
	repo := oneRepo(t)
	if err := SwitchBranch(repo, "main", "feat/feed"); err != nil {
		t.Fatal(err)
	}
	currentBranch, err := runGit(repo, "branch", "--show-current")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(currentBranch) != "feat/feed" {
		t.Fatalf("current branch = %q, want feat/feed", currentBranch)
	}
}
