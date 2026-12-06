package git

import "strings"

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
