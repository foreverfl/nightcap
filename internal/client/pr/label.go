package pr

const (
	ReadPRLabel            = "nightcap:read-pr"
	readPRLabelColor       = "7057FF"
	readPRLabelDescription = "read the PR body, then merge"
)

// AddLabel puts nightcap:read-pr on the PR whose head is branch, creating the label in the repo when it is missing.
func AddLabel(repoDir, appToken, branch string) error {
	// --add-label fails on a label the repo does not have yet; --force keeps this from failing when it does
	if _, err := runGhAs(repoDir, appToken, "label", "create", ReadPRLabel, "--color", readPRLabelColor, "--description", readPRLabelDescription, "--force"); err != nil {
		return err
	}
	_, err := runGhAs(repoDir, appToken, "pr", "edit", branch, "--add-label", ReadPRLabel)
	return err
}
