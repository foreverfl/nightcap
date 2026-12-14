package state

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Load reads the state file at path, or returns an empty State when the file does not exist yet.
func Load(path string) (State, error) {
	loaded := State{PRs: map[string]PR{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return loaded, nil
	}
	if err != nil {
		return loaded, err
	}
	if err := json.Unmarshal(data, &loaded); err != nil {
		return loaded, err
	}
	return loaded, nil
}

// Save writes current to path through a temp file and a rename, so a crash never leaves half a file.
func Save(path string, current State) error {
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tempFile, err := os.CreateTemp(filepath.Dir(path), "state-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tempFile.Name())
	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}
	return os.Rename(tempFile.Name(), path)
}

// SaveCommit records how commitTitle of the PR prSlug ended, stamped with the current time, keeping the rest of the state file.
func SaveCommit(path, prSlug, commitTitle string, commit Commit) error {
	current, err := Load(path)
	if err != nil {
		return err
	}
	pr := current.PRs[prSlug]
	if pr.Commits == nil {
		pr.Commits = map[string]Commit{}
	}
	commit.UpdatedAt = time.Now().UTC()
	pr.Commits[commitTitle] = commit
	current.PRs[prSlug] = pr
	return Save(path, current)
}

// DeletePR deletes everything recorded for the PR prSlug, so the next pass takes all its commits again.
func DeletePR(path, prSlug string) error {
	current, err := Load(path)
	if err != nil {
		return err
	}
	delete(current.PRs, prSlug)
	return Save(path, current)
}

// SavePRStatus notes the PR URL and state gh reported for the PR prSlug, keeping the rest of the state file.
func SavePRStatus(path, prSlug, prURL, prState string) error {
	current, err := Load(path)
	if err != nil {
		return err
	}
	pr := current.PRs[prSlug]
	pr.PRURL, pr.PRState = prURL, prState
	current.PRs[prSlug] = pr
	return Save(path, current)
}

// IsAccepted reports whether commitTitle of the PR prSlug ended green or read-code in the state file at path.
func IsAccepted(path, prSlug, commitTitle string) (bool, error) {
	current, err := Load(path)
	if err != nil {
		return false, err
	}
	return current.PRs[prSlug].Commits[commitTitle].IsAccepted(), nil
}

// StopReason returns why a commit of the PR prSlug stopped after since, or "" when none did or the file does not read.
func StopReason(path, prSlug string, since time.Time) string {
	current, _ := Load(path)
	for _, commit := range current.PRs[prSlug].Commits {
		if commit.Result == "stopped" && commit.UpdatedAt.After(since) {
			return commit.Reason
		}
	}
	return ""
}
