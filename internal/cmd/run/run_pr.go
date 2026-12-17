package run

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"nightcap/internal/client/claude"
	"nightcap/internal/client/git"
	"nightcap/internal/client/pr"
	"nightcap/internal/rule/usage"
	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
	"nightcap/internal/ui/indent"
)

// runPR takes the top PR that still has a commit to run and runs its commits until one is not accepted.
// picked is that PR, nil when there was none; finished is true when every commit of it ended accepted.
func runPR(ctx context.Context, stdout io.Writer, nightRun nightRunSettings, planPath, planText string, startUsage *usage.Usage) (picked *plan.PR, finished bool, err error) {
	saved, err := state.Load(nightRun.statePath)
	if err != nil {
		return picked, false, err
	}
	var prsToDo []plan.PR
	hasPR := map[string]bool{}
	baseFor := map[string]string{}
	previousOpenBranch := ""
	stackBelow := map[string][]string{} // the open PRs a new PR stacks onto, bottom first
	var openStack []string              // the open PRs right above in the plan, unbroken, bottom first
	for _, planPR := range plan.Parse(planText) {
		setHasTestFromFrontmatter(planPR, nightRun.frontmatter.Test)
		baseFor[planPR.Slug] = nightRun.frontmatter.Base
		if previousOpenBranch != "" {
			baseFor[planPR.Slug] = previousOpenBranch
		}
		stackBelow[planPR.Slug] = openStack
		previousOpenBranch = ""
		openStack = nil
		if len(planPR.Commits) > 0 {
			view, err := pr.ViewBranch(nightRun.frontmatter.Repo, planPR.Type+"/"+planPR.Slug)
			if err != nil {
				return picked, false, err
			}
			if err := state.SavePRStatus(nightRun.statePath, planPR.Slug, view.URL, view.State); err != nil {
				return picked, false, err
			}
			if view.State == "MERGED" {
				fmt.Fprintf(stdout, "skip %s: PR merged\n", planPR.Title)
				continue
			}
			if view.State == "CLOSED" {
				if err := git.DeleteBranch(nightRun.frontmatter.Repo, planPR.Type+"/"+planPR.Slug); err != nil {
					return picked, false, err
				}
				if _, err := git.DeleteRemoteBranch(nightRun.frontmatter.Repo, planPR.Type+"/"+planPR.Slug); err != nil {
					return picked, false, err
				}
				if err := state.DeletePR(nightRun.statePath, planPR.Slug); err != nil {
					return picked, false, err
				}
				fmt.Fprintf(stdout, "redo %s: PR closed\n", planPR.Title)
				prsToDo = append(prsToDo, planPR)
				continue
			}
			hasPR[planPR.Slug] = view.State == "OPEN"
			if hasPR[planPR.Slug] {
				previousOpenBranch = planPR.Type + "/" + planPR.Slug
				openStack = append(slices.Clone(stackBelow[planPR.Slug]), view.URL)
			}
		}
		if saved.PRs[planPR.Slug].IsDone(planPR.CheckedTitles()) {
			continue // its branch above still becomes the base of the PR below
		}
		prsToDo = append(prsToDo, planPR)
	}
	planPR, ok := plan.Pick(prsToDo)
	if !ok {
		fmt.Fprintf(stdout, "%s: nothing to take\n", planPath)
		return nil, false, nil
	}
	picked = &planPR
	base := baseFor[planPR.Slug]
	branchFrom := base
	if base == nightRun.frontmatter.Base {
		// origin/main, not main: the local main may not be pulled since PRs were merged on GitHub
		branchFrom = "origin/" + base
	}
	branch := planPR.Type + "/" + planPR.Slug
	if err := git.SwitchBranch(nightRun.frontmatter.Repo, branchFrom, branch); err != nil {
		return picked, false, err
	}
	repoDir := nightRun.frontmatter.Repo
	fmt.Fprintln(stdout, planPath)
	indent.Fprintf(stdout, 1, "branch: %s\n", branch)
	for _, commit := range planPR.Commits {
		_, hasTestCommand := nightRun.frontmatter.Test.CommandFor(commit.Area)
		if commit.HasTest {
			indent.Fprintf(stdout, 1, "take  %s\n", commit.Title)
		} else if !hasTestCommand {
			indent.Fprintf(stdout, 1, "skip  %s: no test command for area %s\n", commit.Title, commit.Area)
		} else {
			indent.Fprintf(stdout, 1, "skip  %s\n", commit.Title)
		}
	}

	lastAcceptedTitle := ""
	for index, commit := range planPR.Commits {
		if !commit.HasTest {
			continue
		}
		if done, _ := state.IsAccepted(nightRun.statePath, planPR.Slug, commit.Title); done {
			lastAcceptedTitle = commit.Title
			continue // done in an earlier run; the plan still shows it as [ ]
		}
		// a failed /usage reads as unknown usage; the percent limits are skipped and the rate-limit error is trusted instead
		usageJSON, _ := claude.SpawnUsageCheck(ctx)
		current, _ := usage.Read(usageJSON)
		if !startUsage.Known {
			*startUsage = current
		}
		loaded := nightRun.loaded
		if reason := usage.StopReason(time.Now(), current, loaded.LimitSession, loaded.LimitWeeklyAll, loaded.WorkStart); reason != "" {
			indent.Fprintf(stdout, 1, "stop: %s\n", reason)
			return picked, false, state.SaveCommit(nightRun.statePath, planPR.Slug, commit.Title, state.Commit{Result: "stopped", Reason: reason})
		}
		if err := runCommit(ctx, stdout, nightRun, repoDir, branchFrom, planPR.Slug, index+1, commit); err != nil {
			return picked, false, err
		}
		accepted, err := state.IsAccepted(nightRun.statePath, planPR.Slug, commit.Title)
		if err != nil {
			return picked, false, err
		}
		if !accepted {
			return picked, false, nil // red, blocked or stopped: the commits below stand on this one
		}
		lastAcceptedTitle = commit.Title
	}
	if lastAcceptedTitle == "" {
		return picked, true, nil // every commit was skipped: the branch has no commit to open a PR with
	}
	if err := openPR(ctx, stdout, nightRun, repoDir, branchFrom, base, stackBelow[planPR.Slug], planPR, lastAcceptedTitle, hasPR[planPR.Slug]); err != nil {
		return picked, false, err
	}
	if err := labelWhenFinished(ctx, stdout, nightRun.statePath, repoDir, planPR, nightRun.loaded); err != nil {
		return picked, false, err
	}
	return picked, true, nil
}

// setHasTestFromFrontmatter turns HasTest on for every commit of planPR whose area test: names a command for, and off for the rest,
// whatever its DONE line says. A "none" commit leaves no commit to test, so it is always off.
func setHasTestFromFrontmatter(planPR plan.PR, commands plan.TestCommands) {
	for i, commit := range planPR.Commits {
		_, hasTestCommand := commands.CommandFor(commit.Area)
		planPR.Commits[i].HasTest = hasTestCommand && commit.Area != "none"
	}
}
