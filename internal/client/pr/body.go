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
	Summary     string
	Commits     []BodyCommit
	Risks       []string
	TestTail    string
	ReviewOrder string // the flows claude wrote from the diff; empty means list each commit's WHAT and DONE instead

	IsMissingEnglish     bool // translation failed, so the risk section opens with "no English block (translation failed)"
	IsMissingReviewOrder bool // claude could not write the review order, so the risk section says "no review order"
}

// HasScreenshots reports whether any commit has a screenshot, so the body gets a ## Screens section.
func (input BodyInput) HasScreenshots() bool {
	return slices.ContainsFunc(input.Commits, func(commit BodyCommit) bool { return commit.ScreenshotURL != "" })
}

// HasNoRisk reports whether the risk section would be empty: no missing English or review order, no read-code reason and no risk line.
func (input BodyInput) HasNoRisk() bool {
	hasReadCode := slices.ContainsFunc(input.Commits, func(commit BodyCommit) bool { return commit.ReadCodeReason != "" })
	return !input.IsMissingEnglish && !input.IsMissingReviewOrder && !hasReadCode && len(input.Risks) == 0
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

// BuildBilingualBody returns the English body translated from the Korean one, a "---", then the Korean one.
// When translate fails it returns the Korean one alone, with "no English block (translation failed)" first in its risks.
func BuildBilingualBody(input BodyInput, translate func(korean string) (string, error)) (string, error) {
	korean, err := BuildBody(input)
	if err != nil {
		return "", err
	}
	english, translateErr := translate(korean)
	if translateErr != nil {
		input.IsMissingEnglish = true
		return BuildBody(input)
	}
	return english + "\n\n---\n\n" + korean, nil
}
