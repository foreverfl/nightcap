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

// Run prints what in each plan file of args a night run cannot use, as lintOnePlanFile finds it,
// then every file that two of them name on WHERE. It fails when it finds any of those or cannot read a file.
func Run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("lint: name a plan file")
	}
	hasAnyProblem := false
	var planFiles []verdict.PlanFile
	for _, planPath := range args {
		hasProblem, err := lintOnePlanFile(planPath, stdout)
		if err != nil {
			return err
		}
		if hasProblem {
			hasAnyProblem = true
		}
		planText, err := os.ReadFile(planPath)
		if err != nil {
			return err
		}
		planFiles = append(planFiles, verdict.PlanFile{Path: planPath, Text: string(planText)})
	}
	for _, sharedChange := range verdict.FindSharedChanges(planFiles) {
		fmt.Fprintf(stdout, "both change %s: %s\n", sharedChange.ChangedFile, strings.Join(sharedChange.PlanFiles, ", "))
		hasAnyProblem = true
	}
	if hasAnyProblem {
		return errors.New("lint: the plan has problems")
	}
	return nil
}

// lintOnePlanFile prints what in the plan file at planPath a night run cannot use: 👤 PRs, PRs or commits without a mark or [repo/area] tag,
// areas with no test: command or not in plan.Areas, and unreadable WHERE paths; hasProblem is true for anything but a 👤 PR.
func lintOnePlanFile(planPath string, stdout io.Writer) (hasProblem bool, err error) {
	planText, err := os.ReadFile(planPath)
	if err != nil {
		return false, err
	}
	meta, err := plan.ParseMeta(string(planText))
	if err != nil {
		return false, err
	}
	planPRs := plan.Parse(string(planText))
	if len(planPRs) == 0 {
		fmt.Fprintln(stdout, "no PR with type: slug")
		return true, nil
	}
	for _, planPR := range planPRs {
		if planPR.IsPerson() {
			fmt.Fprintf(stdout, "person: %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
			continue
		}
		if planPR.Mark == plan.MarkNone {
			fmt.Fprintf(stdout, "no mark: %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
			fmt.Fprintf(stdout, "    put 📄 after ##, or 👤 for a PR a person does: ## 📄 %s: %s (%s)\n", planPR.Type, planPR.Title, planPR.Slug)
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
	return hasProblem, nil
}

// canNeverMatchAChangedFile reports a WHERE path no git path can equal, since git names changed files from the repo root.
func canNeverMatchAChangedFile(path string) bool {
	return strings.Contains(path, " ") || strings.HasPrefix(path, "/") || strings.HasPrefix(path, "~") || strings.Contains(path, "..")
}
