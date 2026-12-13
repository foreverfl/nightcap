package run

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"nightcap/internal/client/claude"
	"nightcap/internal/client/ghapp"
	"nightcap/internal/client/git"
	"nightcap/internal/client/pr"
	"nightcap/internal/store/config"
	"nightcap/internal/store/events"
	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
	"nightcap/internal/ui/indent"
)

// openPR pushes planPR's branch and opens its PR, or rewrites the body when hasPR. The caller has checked that commitTitle was accepted.
func openPR(ctx context.Context, stdout io.Writer, nightRun nightRunSettings, repoDir, base string, stackBelow []string, planPR plan.PR, commitTitle string, hasPR bool) error {
	saved, err := state.Load(nightRun.statePath)
	if err != nil {
		return err
	}
	branch := planPR.Type + "/" + planPR.Slug
	if err := git.Push(repoDir, branch); err != nil {
		return err
	}
	changes, err := git.ChangedFiles(repoDir, base)
	if err != nil {
		return err
	}
	addedLines, err := git.AddedLines(repoDir, base)
	if err != nil {
		return err
	}
	input := pr.BodyInputFrom(planPR, saved.PRs[planPR.Slug], commitTitle)
	input.Risks = pr.RiskLines(changes, addedLines)
	diff, err := git.Diff(repoDir, base)
	if err != nil {
		return err
	}
	reviewOrder, reviewOrderErr := claude.ReviewOrder(ctx, diff)
	input.ReviewOrder, input.IsMissingReviewOrder = reviewOrder, reviewOrderErr != nil
	if reviewOrderErr != nil {
		indent.Fprintf(stdout, 1, "review order failed: %s\n", strings.TrimSpace(reviewOrderErr.Error()))
	}
	before, after, beforeAfterErr := claude.BeforeAfter(ctx, joinAcceptedUnits(planPR, saved.PRs[planPR.Slug]))
	input.Before, input.After, input.IsMissingBeforeAfter = before, after, beforeAfterErr != nil
	translate := func(texts []string) ([]string, error) { return claude.TranslatePlanText(ctx, texts) }
	secondLang := pickSecondLanguage(nightRun.loaded.Lang)
	translateBody := func(english string) (string, error) { return claude.TranslateBody(ctx, english, secondLang) }
	body, err := pr.BuildBodyWithSecondBlock(pr.TranslatePlanText(input, translate), input.Summary, secondLang, translateBody)
	if err != nil {
		return err
	}
	appToken, err := appToken(ctx, nightRun.loaded, repoDir)
	if err != nil {
		return err
	}
	if hasPR {
		return pr.EditBody(repoDir, appToken, branch, body)
	}
	title := planPR.Title
	if slices.Contains(nightRun.loaded.Lang, "en") {
		// a failed translation keeps the Korean title, so a title never stops the night
		if english, err := claude.TranslateTitle(ctx, planPR.Title); err == nil && english != "" {
			title = english
		}
	}
	prURL, err := pr.Create(repoDir, appToken, base, planPR.Type+": "+title, body)
	if err != nil {
		return err
	}
	indent.Fprintf(stdout, 1, "PR: %s\n", prURL)
	appendEvent(nightRun.runPath, events.Event{Kind: "pr_open", At: time.Now(), PR: planPR.Slug, Commit: commitTitle, URL: prURL})
	if len(stackBelow) > 0 {
		if err := pr.LinkStack(repoDir, appToken, append(stackBelow, prURL)); err != nil {
			return err
		}
	}
	return state.SavePRStatus(nightRun.statePath, planPR.Slug, prURL, "OPEN")
}

// pickSecondLanguage returns the first of langs that is not "en", e.g. [en, ja] → "ja"; "" when there is none.
func pickSecondLanguage(langs []string) string {
	for _, lang := range langs {
		if lang != "en" {
			return lang
		}
	}
	return ""
}

// joinAcceptedUnits returns the plan text of planPR's units that ended green or read-code, one after another, for claude.BeforeAfter.
func joinAcceptedUnits(planPR plan.PR, savedPR state.PR) string {
	var bodies []string
	for _, commit := range planPR.Commits {
		if savedPR.Commits[commit.Title].IsAccepted() {
			bodies = append(bodies, commit.Body)
		}
	}
	return strings.Join(bodies, "\n\n")
}

// appToken returns a fresh token for the App nightcap.yml names on the repo at repoDir, or "" when it names none.
// It is asked right before each use because a token dies after an hour and a night runs longer.
func appToken(ctx context.Context, loaded config.Config, repoDir string) (string, error) {
	if loaded.AppID == 0 || loaded.AppKey == "" {
		return "", nil
	}
	jwt, err := ghapp.JWT(loaded.AppID, loaded.AppKey)
	if err != nil {
		return "", fmt.Errorf("app: %w", err)
	}
	ownerRepo, err := pr.RepoName(repoDir)
	if err != nil {
		return "", err
	}
	token, err := ghapp.Token(ctx, jwt, ownerRepo)
	if err != nil {
		return "", fmt.Errorf("app: %w", err)
	}
	return token, nil
}

// labelWhenFinished adds, once every commit is done, the label the PR's mark names, and turns on auto-merge for 🤖.
func labelWhenFinished(ctx context.Context, stdout io.Writer, statePath, repoDir string, planPR plan.PR, loaded config.Config) error {
	saved, err := state.Load(statePath)
	if err != nil {
		return err
	}
	for _, commit := range planPR.Commits {
		if !saved.PRs[planPR.Slug].Commits[commit.Title].IsAccepted() {
			return nil
		}
	}
	branch := planPR.Type + "/" + planPR.Slug
	label := pr.ReadingLabel(planPR.Mark)
	appToken, err := appToken(ctx, loaded, repoDir)
	if err != nil {
		return err
	}
	if err := pr.AddLabel(repoDir, appToken, branch, label); err != nil {
		return err
	}
	indent.Fprintf(stdout, 1, "label: %s\n", label)
	if planPR.Mark == plan.MarkAuto {
		if err := pr.EnableAutoMerge(repoDir, appToken, branch, loaded.MergeMethod); err != nil {
			return err
		}
		indent.Fprintf(stdout, 1, "auto-merge: %s\n", branch)
	}
	return nil
}
