package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasUncommittedChangesIsFalseInACleanRepo(t *testing.T) {
	isDirty, err := HasUncommittedChanges(oneRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	if isDirty {
		t.Fatal("isDirty = true, want false")
	}
}

func TestHasUncommittedChangesCountsANewFile(t *testing.T) {
	repo := oneRepo(t)
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	isDirty, err := HasUncommittedChanges(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !isDirty {
		t.Fatal("isDirty = false, want true")
	}
}
