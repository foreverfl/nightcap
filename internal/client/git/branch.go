package git

import "strings"

// CurrentBranch returns the name of the branch checked out in repoDir.
func CurrentBranch(repoDir string) (string, error) {
	branch, err := runGit(repoDir, "rev-parse", "--abbrev-ref", "HEAD")
	return strings.TrimSpace(branch), err
}

// HeadCommit returns the hash of the commit checked out in repoDir.
func HeadCommit(repoDir string) (string, error) {
	commit, err := runGit(repoDir, "rev-parse", "HEAD")
	return strings.TrimSpace(commit), err
}

// CommitsSince returns the short hashes of the commits made in repoDir after base, oldest first.
func CommitsSince(repoDir, base string) ([]string, error) {
	hashes, err := runGit(repoDir, "log", "--reverse", "--format=%h", base+"..HEAD")
	return strings.Fields(hashes), err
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

// Fetch updates repo's origin/* branches from origin, leaving the local branches as they are.
func Fetch(repo string) error {
	_, err := runGit(repo, "fetch", "-q", "origin")
	return err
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
