package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ScreensBranch holds only pictures, so it shares no history with main or any PR branch.
const ScreensBranch = "nightcap-screens"

// PushScreen adds the picture at picturePath to origin's ScreensBranch as branchPath, e.g. "blog-v2/front-screenshots/1.png", and pushes it.
// It never checks anything out, so the repo's files and current branch stay as they are; the first push starts the branch with no parent.
func PushScreen(repo, picturePath, branchPath string) error {
	indexDir, err := os.MkdirTemp("", "nightcap-screen-index")
	if err != nil {
		return err
	}
	defer os.RemoveAll(indexDir)
	indexPath := filepath.Join(indexDir, "index")

	// 1. ls-remote: ask origin whether the branch exists yet
	remoteHeads, err := runGit(repo, "ls-remote", "--heads", "origin", "refs/heads/"+ScreensBranch)
	if err != nil {
		return err
	}
	var parentArgs []string
	if remoteHeads != "" {
		// 2. fetch + read-tree: load the branch's current pictures into the temp index
		if _, err := runGit(repo, "fetch", "-q", "origin", ScreensBranch); err != nil {
			return err
		}
		if _, err := runGitWithIndex(repo, indexPath, "read-tree", "FETCH_HEAD"); err != nil {
			return err
		}
		parentArgs = []string{"-p", "FETCH_HEAD"}
	}

	// 3. hash-object: store the picture in .git/objects and get its hash
	blob, err := runGit(repo, "hash-object", "-w", picturePath)
	if err != nil {
		return err
	}
	// 4. update-index: list that hash in the temp index under branchPath
	if _, err := runGitWithIndex(repo, indexPath, "update-index", "--add", "--cacheinfo", "100644,"+strings.TrimSpace(blob)+","+branchPath); err != nil {
		return err
	}
	// 5. write-tree: turn the temp index into a folder snapshot (a tree)
	tree, err := runGitWithIndex(repo, indexPath, "write-tree")
	if err != nil {
		return err
	}
	// 6. commit-tree: wrap the tree in a commit on top of the fetched branch, or with no parent the first time
	commitArgs := append([]string{"-c", "user.name=nightcap", "-c", "user.email=nightcap@localhost", "commit-tree", strings.TrimSpace(tree), "-m", "chore: add " + branchPath}, parentArgs...)
	commit, err := runGit(repo, commitArgs...)
	if err != nil {
		return err
	}
	// 7. push: move origin's branch to that commit
	_, err = runGit(repo, "push", "-q", "origin", strings.TrimSpace(commit)+":refs/heads/"+ScreensBranch)
	return err
}

// runGitWithIndex is runGit with GIT_INDEX_FILE set, so staging goes to indexPath instead of the repo's own index.
func runGitWithIndex(repo, indexPath string, args ...string) (string, error) {
	command := exec.Command("git", append([]string{"-C", repo}, args...)...)
	command.Env = append(os.Environ(), "GIT_INDEX_FILE="+indexPath)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, output)
	}
	return string(output), nil
}
