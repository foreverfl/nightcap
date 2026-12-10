package lint

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"nightcap/internal/rule/verdict"
	"nightcap/internal/store/plan"
)

// Run prints what in the plan file args[0] a night run cannot use: 👤 PRs, PRs without a mark,
// commits whose area has no command under the frontmatter's test: (checked only when test: is there),
// commits without a "[repo/area]" tag or with an area not in plan.Areas, and unreadable WHERE paths.
// It fails when it finds any of those or cannot read the file.
func Run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("lint: name a plan file")
	}
	planText, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	meta, err := plan.ParseMeta(string(planText))
	if err != nil {
		return err
	}
	planPRs := plan.Parse(string(planText))
	if len(planPRs) == 0 {
		fmt.Fprintln(stdout, "no PR with type: slug")
		return errors.New("lint: the plan has problems")
	}
	hasProblem := false
	for _, planPR := range planPRs {
		if planPR.IsPerson() {
			fmt.Fprintf(stdout, "person: %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
			continue
		}
		if planPR.Mark == plan.MarkNone {
			fmt.Fprintf(stdout, "no mark: %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
			fmt.Fprintf(stdout, "    put 🤖 or 📄 after ##, or 👤 for a PR a person does: ## 📄 %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
			hasProblem = true
			continue
		}
		fmt.Fprintf(stdout, "PR: %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
		for _, commit := range planPR.Commits {
			_, hasTestCommand := meta.Test.CommandFor(commit.Area)
			isRunnableArea := commit.Area != "" && commit.Area != "none"
			// test: {front: npm test} with a [blog-v2/back] unit → back runs at night but has no command to judge it
			if isRunnableArea && !meta.Test.IsEmpty() && !hasTestCommand {
				fmt.Fprintf(stdout, "  no test command for area %s: %s\n", commit.Area, commit.Title)
				fmt.Fprintf(stdout, "    add %s: <command> under test: in the frontmatter\n", commit.Area)
				hasProblem = true
			}
			if commit.Area == "" {
				fmt.Fprintf(stdout, "  no tag: %s\n", commit.Title)
				fmt.Fprintf(stdout, "    start the title with [repo/area], area one of: %s\n", strings.Join(plan.Areas, ", "))
				hasProblem = true
			} else if !slices.Contains(plan.Areas, commit.Area) {
				fmt.Fprintf(stdout, "  unknown area %s: %s\n", commit.Area, commit.Title)
				fmt.Fprintf(stdout, "    area must be one of: %s\n", strings.Join(plan.Areas, ", "))
				hasProblem = true
			}
			for _, path := range verdict.WherePaths(commit.Body) {
				if canNeverMatchAChangedFile(path) {
					fmt.Fprintf(stdout, "  WHERE path not readable: %s\n", path)
					fmt.Fprintln(stdout, "    write it from the repo root, without spaces, ~, a leading / or ..")
					hasProblem = true
				}
			}
		}
	}
	if hasProblem {
		return errors.New("lint: the plan has problems")
	}
	return nil
}

// canNeverMatchAChangedFile reports a WHERE path no git path can equal, since git names changed files from the repo root.
func canNeverMatchAChangedFile(path string) bool {
	return strings.Contains(path, " ") || strings.HasPrefix(path, "/") || strings.HasPrefix(path, "~") || strings.Contains(path, "..")
}
