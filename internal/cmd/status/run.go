package status

import (
	"errors"
	"fmt"
	"io"
	"os"

	"nightcap/internal/client/git"
	"nightcap/internal/store/plan"
)

// Run prints the repo the frontmatter of the plan file args[0] names, and the branch that repo is on.
// It fails when no plan file is named, the plan or its frontmatter does not read, or git fails.
func Run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("status: name a plan file")
	}
	planText, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	meta, err := plan.ParseMeta(string(planText))
	if err != nil {
		return err
	}
	if meta.Repo == "" {
		return errors.New("status: the plan's frontmatter needs repo")
	}
	currentBranch, err := git.WorktreeBranch(meta.Repo)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, meta.Repo)
	fmt.Fprintln(stdout, "  "+currentBranch)
	return nil
}
