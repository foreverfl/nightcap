package git

import (
	"os"
	"path/filepath"
	"strings"
)

// AddWorktree checks branch out in worktreeDir and returns that folder.
// A new branch starts from base; an existing folder or branch is reused as it is.
func AddWorktree(repo, base, branch, worktreeDir string) (string, error) {
	if _, err := os.Stat(worktreeDir); err == nil {
		return worktreeDir, nil
	}
	args := []string{"worktree", "add", worktreeDir, branch}
	if !branchExists(repo, branch) {
		args = []string{"worktree", "add", "-b", branch, worktreeDir, base}
	}
	if _, err := runGit(repo, args...); err != nil {
		return "", err
	}
	return worktreeDir, nil
}

// RemoveWorktree deletes the worktree at worktreeDir, uncommitted changes included; the branch stays.
func RemoveWorktree(repo, worktreeDir string) error {
	_, err := runGit(repo, "worktree", "remove", "--force", worktreeDir)
	return err
}

// RepoOf returns the main repo folder that the worktree at worktreeDir belongs to.
func RepoOf(worktreeDir string) (string, error) {
	commonGitDir, err := runGit(worktreeDir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return filepath.Dir(strings.TrimSpace(commonGitDir)), nil
}

// WorktreeBranch returns the name of the branch checked out in worktreeDir.
func WorktreeBranch(worktreeDir string) (string, error) {
	branch, err := runGit(worktreeDir, "rev-parse", "--abbrev-ref", "HEAD")
	return strings.TrimSpace(branch), err
}

// DeleteBranch deletes the local branch in repo, unpushed commits included; a branch that is not there is left alone.
func DeleteBranch(repo, branch string) error {
	if !branchExists(repo, branch) {
		return nil
	}
	_, err := runGit(repo, "branch", "-D", branch)
	return err
}

// ListWorktrees returns one line per worktree of repo, as `git worktree list` prints them.
func ListWorktrees(repo string) ([]string, error) {
	output, err := runGit(repo, "worktree", "list")
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(output), "\n"), nil
}

// RestoreBranch throws away repo's uncommitted changes and untracked files, keeping the ignored ones, and checks branch out again.
func RestoreBranch(repo, branch string) error {
	for _, args := range [][]string{{"reset", "-q", "--hard"}, {"clean", "-q", "-fd"}, {"switch", "-q", branch}} {
		if _, err := runGit(repo, args...); err != nil {
			return err
		}
	}
	return nil
}

// SwitchBranch checks branch out in repo's own folder, creating it from base when it does not exist yet.
func SwitchBranch(repo, base, branch string) error {
	args := []string{"switch", "-q", branch}
	if !branchExists(repo, branch) {
		args = []string{"switch", "-q", "-c", branch, base}
	}
	_, err := runGit(repo, args...)
	return err
}

// branchExists reports whether repo has a local branch with that name.
func branchExists(repo, branch string) bool {
	_, err := runGit(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	return err == nil
}
