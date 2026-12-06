package git

import "strings"

// HasUncommittedChanges reports whether repo has a modified, staged or untracked file; an ignored file does not count.
func HasUncommittedChanges(repo string) (bool, error) {
	statusLines, err := runGit(repo, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(statusLines) != "", nil
}
