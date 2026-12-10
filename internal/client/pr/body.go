package pr

import (
	_ "embed"
	"slices"
	"strings"
	"text/template"

	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
)

//go:embed prompts/pr.md
var bodyTemplateText string

var bodyTemplate = template.Must(template.New("pr").Parse(bodyTemplateText))

// BodyCommit is one finished commit as the PR description lists it; ReadCodeReason is empty unless its verdict was read-code,
// and ScreenshotURL is empty unless its e2e test left a screenshot on the nightcap-screens branch.
type BodyCommit struct {
	Title          string
	What           string
	Done           string
	ReadCodeReason string
	ScreenshotURL  string
}

// BodyInput is everything the PR description is built from: the line under the ## line, the finished commits,
// the lines RiskLines picked from the diff, the flows ReviewOrder wrote and the last check's tail.
type BodyInput struct {
	Before      string // the whole PR's scene today, one or two lines; empty leaves out ## Before and ## After
	After       string // the same scene once the PR is merged
	Summary     string
	Commits     []BodyCommit
	Risks       []string
	TestTail    string
	ReviewOrder string // the flows claude wrote from the diff; empty means list each commit's WHAT and DONE instead

	FailedTranslationLang  string // the second language whose block failed to translate, so the risk section opens with "no <lang> block (translation failed)"
	IsPlanTextUntranslated bool   // translating the plan text failed, so the risk section says "plan text not translated"
	IsMissingReviewOrder   bool   // claude could not write the review order, so the risk section says "no review order"
	IsMissingBeforeAfter   bool   // claude could not write Before and After, so the risk section says "no before and after"
}

// HasScreenshots reports whether any commit has a screenshot, so the body gets a ## Screens section.
func (input BodyInput) HasScreenshots() bool {
	return slices.ContainsFunc(input.Commits, func(commit BodyCommit) bool { return commit.ScreenshotURL != "" })
}

// HasNoRisk reports whether the risk section would be empty: no missing block, untranslated plan text, missing review order or missing Before and After, no read-code reason and no risk line.
func (input BodyInput) HasNoRisk() bool {
	hasReadCode := slices.ContainsFunc(input.Commits, func(commit BodyCommit) bool { return commit.ReadCodeReason != "" })
	return input.FailedTranslationLang == "" && !input.IsPlanTextUntranslated && !input.IsMissingReviewOrder && !input.IsMissingBeforeAfter && !hasReadCode && len(input.Risks) == 0
}

// UniqueRisks returns the commits' read-code reasons, then the diff's risk lines, each once, in the order they first appear.
func (input BodyInput) UniqueRisks() []string {
	var candidates []string
	for _, commit := range input.Commits {
		if commit.ReadCodeReason != "" {
			candidates = append(candidates, commit.ReadCodeReason)
		}
	}
	candidates = append(candidates, input.Risks...)
	var unique []string
	for _, line := range candidates {
		if !slices.Contains(unique, line) {
			unique = append(unique, line)
		}
	}
	return unique
}

// BodyInputFrom returns the PR body's values: planPR's summary and every commit that ended green or read-code.
func BodyInputFrom(planPR plan.PR, savedPR state.PR, lastCommitTitle string) BodyInput {
	input := BodyInput{Summary: planPR.Summary, TestTail: savedPR.Commits[lastCommitTitle].TestTail}
	for _, commit := range planPR.Commits {
		record := savedPR.Commits[commit.Title]
		if !record.IsAccepted() {
			continue
		}
		bodyCommit := BodyCommit{Title: commit.Title, What: plan.LabelValue(commit.Body, "WHAT"), Done: plan.LabelValue(commit.Body, "DONE"), ScreenshotURL: record.ScreenshotURL}
		if record.Result == "read-code" {
			bodyCommit.ReadCodeReason = record.Reason
		}
		input.Commits = append(input.Commits, bodyCommit)
	}
	return input
}

// BuildBody fills prompts/pr.md with input and returns the PR body.
func BuildBody(input BodyInput) (string, error) {
	var body strings.Builder
	if err := bodyTemplate.Execute(&body, input); err != nil {
		return "", err
	}
	return body.String(), nil
}

// TranslatePlanText returns input with its summary and each commit's title, WHAT and DONE replaced by translate's English, asked in one call.
// When translate fails or returns another count, the plan's own text stays and the risk section opens with "plan text not translated".
func TranslatePlanText(input BodyInput, translate func(texts []string) ([]string, error)) BodyInput {
	texts := []string{input.Summary}
	for _, commit := range input.Commits {
		texts = append(texts, commit.Title, commit.What, commit.Done)
	}
	english, err := translate(texts)
	if err != nil || len(english) != len(texts) {
		input.IsPlanTextUntranslated = true
		return input
	}
	input.Summary = english[0]
	// a copy, so the caller's commits keep the plan's own text
	input.Commits = slices.Clone(input.Commits)
	for i := range input.Commits {
		input.Commits[i].Title = english[1+3*i]
		input.Commits[i].What = english[2+3*i]
		input.Commits[i].Done = english[3+3*i]
	}
	return input
}

// BuildBodyWithSecondBlock returns the English body, then, when lang is not empty, a "---" and that body translated into lang
// with planSummary, as the plan wrote it, under its ## What.
// When translate fails it returns the English body alone, with "no <lang> block (translation failed)" first in its risks.
func BuildBodyWithSecondBlock(input BodyInput, planSummary, lang string, translate func(english string) (string, error)) (string, error) {
	english, err := BuildBody(input)
	if err != nil || lang == "" {
		return english, err
	}
	secondBlock, err := translate(english)
	if err != nil {
		input.FailedTranslationLang = lang
		return BuildBody(input)
	}
	return english + "\n\n---\n\n" + replaceWhat(secondBlock, planSummary), nil
}

// replaceWhat returns translatedBlock with the paragraph under "## What" swapped for originalSummary,
// e.g. "## What\n리스트를 표시한다\n\n## Risks" → "## What\n목록을 보여 준다\n\n## Risks".
func replaceWhat(translatedBlock, originalSummary string) string {
	beforeWhat, afterHeading, hasWhat := strings.Cut(translatedBlock, "## What\n")
	if !hasWhat {
		return translatedBlock
	}
	_, afterWhat, hasMore := strings.Cut(afterHeading, "\n\n")
	if !hasMore {
		return beforeWhat + "## What\n" + originalSummary
	}
	return beforeWhat + "## What\n" + originalSummary + "\n\n" + afterWhat
}
