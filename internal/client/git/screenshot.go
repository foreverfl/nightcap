package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ScreensBranch holds only screenshots, so it shares no history with main or any PR branch.
const ScreensBranch = "nightcap-screens"

// PushScreenshot adds the screenshot at screenshotPath to origin's ScreensBranch as fileInScreensBranch, e.g. "blog-v2/front-screenshots/1.png", and pushes it.
// It never checks anything out, so the repo's files and current branch stay as they are; the first push starts the branch with no parent.
// It returns the hash of the pushed commit, which keeps pointing at this screenshot after a later push replaces the file.
func PushScreenshot(repo, screenshotPath, fileInScreensBranch string) (string, error) {
	tempIndexDir, err := os.MkdirTemp("", "nightcap-screenshot-index")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tempIndexDir)
	tempIndexPath := filepath.Join(tempIndexDir, "index")

	// 1. ls-remote: ask origin whether the branch exists yet
	screensBranchLine, err := runGit(repo, "ls-remote", "--heads", "origin", "refs/heads/"+ScreensBranch)
	if err != nil {
		return "", err
	}
	isScreensBranchOnOrigin := screensBranchLine != ""
	var parentCommitArgs []string
	if isScreensBranchOnOrigin {
		// 2. fetch + read-tree: load the branch's current screenshots into the temp index
		if _, err := runGit(repo, "fetch", "-q", "origin", ScreensBranch); err != nil {
			return "", err
		}
		if _, err := runGitWithIndex(repo, tempIndexPath, "read-tree", "FETCH_HEAD"); err != nil {
			return "", err
		}
		parentCommitArgs = []string{"-p", "FETCH_HEAD"}
	}

	// 3. hash-object: store the screenshot in .git/objects and get its hash
	screenshotHash, err := runGit(repo, "hash-object", "-w", screenshotPath)
	if err != nil {
		return "", err
	}
	// 4. update-index: list that hash in the temp index under fileInScreensBranch
	if _, err := runGitWithIndex(repo, tempIndexPath, "update-index", "--add", "--cacheinfo", "100644,"+strings.TrimSpace(screenshotHash)+","+fileInScreensBranch); err != nil {
		return "", err
	}
	// 5. write-tree: turn the temp index into a folder snapshot (a tree)
	treeHash, err := runGitWithIndex(repo, tempIndexPath, "write-tree")
	if err != nil {
		return "", err
	}
	// 6. commit-tree: wrap the tree in a commit on top of the fetched branch, or with no parent the first time
	commitTreeArgs := append([]string{"-c", "user.name=nightcap", "-c", "user.email=nightcap@localhost", "commit-tree", strings.TrimSpace(treeHash), "-m", "chore: add " + fileInScreensBranch}, parentCommitArgs...)
	commitHash, err := runGit(repo, commitTreeArgs...)
	if err != nil {
		return "", err
	}
	// 7. push: move origin's branch to that commit
	pushedCommit := strings.TrimSpace(commitHash)
	if _, err := runGit(repo, "push", "-q", "origin", pushedCommit+":refs/heads/"+ScreensBranch); err != nil {
		return "", err
	}
	return pushedCommit, nil
}

// runGitWithIndex is runGit with GIT_INDEX_FILE set, so staging goes to tempIndexPath instead of the repo's own index.
func runGitWithIndex(repo, tempIndexPath string, args ...string) (string, error) {
	command := exec.Command("git", append([]string{"-C", repo}, args...)...)
	command.Env = append(os.Environ(), "GIT_INDEX_FILE="+tempIndexPath)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, output)
	}
	return string(output), nil
}
