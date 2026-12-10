package pr

import (
	"errors"
	"strings"
	"testing"
)

func TestBuildBodyListsCommitsAndTheReadCodeReason(t *testing.T) {
	body, err := BuildBody(BodyInput{
		Summary: "피드를 보여 준다",
		Commits: []BodyCommit{
			{What: "피드 목록", Done: "go test ./internal/feed 통과"},
			{What: "피드 화면", Done: "go test . 통과", ReadCodeReason: "outside WHERE: main.go"},
		},
		TestTail: "ok  nightcap 0.9s",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"## What",
		"피드를 보여 준다",
		"",
		"## Review order",
		"- 피드 목록: go test ./internal/feed 통과",
		"- 피드 화면: go test . 통과",
		"",
		"## Risks",
		"- outside WHERE: main.go",
		"",
		"## Verified",
		"```",
		"ok  nightcap 0.9s",
		"```",
	}, "\n") + "\n"
	if body != want {
		t.Fatalf("got:\n%s\nwant:\n%s", body, want)
	}
}

func TestBuildBodyPutsBeforeAndAfterAboveWhat(t *testing.T) {
	body, err := BuildBody(BodyInput{
		Before:  "the home screen is empty",
		After:   "the home screen shows the feed",
		Summary: "show the feed",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"## Before",
		"the home screen is empty",
		"",
		"## After",
		"the home screen shows the feed",
		"",
		"## What",
		"show the feed",
		"",
		"## Review order",
		"",
		"## Risks",
		"- none",
		"",
		"## Verified",
		"```",
		"",
		"```",
	}, "\n") + "\n"
	if body != want {
		t.Fatalf("got:\n%s\nwant:\n%s", body, want)
	}
}

func TestBuildBodyPutsAScreenshotUnderScreens(t *testing.T) {
	body, err := BuildBody(BodyInput{
		Summary: "피드를 보여 준다",
		Commits: []BodyCommit{
			{Title: "피드 화면", ScreenshotURL: "https://github.com/foreverfl/blog-v2/blob/nightcap-screens/blog-v2/feed/1.png?raw=true"},
			{Title: "피드 목록"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"## What",
		"피드를 보여 준다",
		"",
		"## Screens",
		"### 피드 화면",
		"![피드 화면](https://github.com/foreverfl/blog-v2/blob/nightcap-screens/blog-v2/feed/1.png?raw=true)",
		"",
		"## Review order",
	}, "\n")
	if !strings.HasPrefix(body, want) {
		t.Fatalf("got:\n%s\nwant it to start with:\n%s", body, want)
	}
}

func TestBuildBodyListsAReasonTwoCommitsShareOnce(t *testing.T) {
	body, err := BuildBody(BodyInput{Commits: []BodyCommit{
		{What: "A", ReadCodeReason: "outside WHERE: model.rs"},
		{What: "B", ReadCodeReason: "outside WHERE: model.rs"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if risk := riskSection(body); risk != "- outside WHERE: model.rs\n" {
		t.Fatalf("got %q, want one line", risk)
	}
}

// riskSection returns the lines of body between "## Risks" and "## Verified".
func riskSection(body string) string {
	_, afterRisk, _ := strings.Cut(body, "## Risks\n")
	risk, _, _ := strings.Cut(afterRisk, "\n## Verified")
	return risk
}

func TestBuildBodyListsRiskLines(t *testing.T) {
	body, err := BuildBody(BodyInput{Risks: []string{"reads an environment variable: internal/feed/client.go"}})
	if err != nil {
		t.Fatal(err)
	}
	if risk := riskSection(body); risk != "- reads an environment variable: internal/feed/client.go\n" {
		t.Fatalf("the risk section should hold the one risk line, got %q", risk)
	}
}

func TestBuildBodyWithNothingRiskySaysNone(t *testing.T) {
	body, err := BuildBody(BodyInput{})
	if err != nil {
		t.Fatal(err)
	}
	if risk := riskSection(body); risk != "- none\n" {
		t.Fatalf("with nothing risky the risk section should say none, got %q", risk)
	}
}

func TestTranslatePlanTextPutsTheEnglishWhatInASingleBlock(t *testing.T) {
	translate := func(texts []string) ([]string, error) { return []string{"show the list"}, nil }

	body, err := BuildBody(TranslatePlanText(BodyInput{Summary: "목록을 보여 준다"}, translate))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(body, "## What\nshow the list\n") || strings.Contains(body, "---") {
		t.Fatalf("want one English block starting with the translated What, got:\n%s", body)
	}
}

func TestTranslatePlanTextThatFailsKeepsThePlanTextAndSaysSo(t *testing.T) {
	failingTranslate := func(texts []string) ([]string, error) { return nil, errors.New("claude down") }

	body, err := BuildBody(TranslatePlanText(BodyInput{Summary: "목록을 보여 준다"}, failingTranslate))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(body, "## What\n목록을 보여 준다\n") || riskSection(body) != "- plan text not translated\n" {
		t.Fatalf("want the plan's own What and one risk line, got:\n%s", body)
	}
}

func TestBuildBodyPutsTheReviewOrderInPlaceOfTheCommitList(t *testing.T) {
	body, err := BuildBody(BodyInput{
		Commits:     []BodyCommit{{What: "피드 목록", Done: "go test 통과"}},
		ReviewOrder: "흐름 1. 실행할 때: 피드를 읽는다",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "## Review order\n흐름 1. 실행할 때: 피드를 읽는다\n") {
		t.Fatalf("the review order should sit under ## Review order, got:\n%s", body)
	}
	if strings.Contains(body, "- 피드 목록: go test 통과") {
		t.Fatalf("with a review order the commit list should be gone, got:\n%s", body)
	}
}

func TestBuildBodyWhenClaudeFailedTheReviewOrderWarnsInTheRiskSection(t *testing.T) {
	body, err := BuildBody(BodyInput{IsMissingReviewOrder: true})
	if err != nil {
		t.Fatal(err)
	}
	if risk := riskSection(body); risk != "- no review order\n" {
		t.Fatalf("a failed review order should leave only no review order in the risk section, got %q", risk)
	}
}

func TestBuildBodyWithSecondBlockPutsTheTranslationUnderADivider(t *testing.T) {
	translate := func(english string) (string, error) { return "## What\n一覧を表示する", nil }

	body, err := BuildBodyWithSecondBlock(BodyInput{Summary: "show the list"}, "一覧を表示する", "ja", translate)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(body, "## What\nshow the list\n") || !strings.HasSuffix(body, "\n\n---\n\n## What\n一覧を表示する") {
		t.Fatalf("want the English block, ---, then the Japanese one, got:\n%s", body)
	}
}

func TestBuildBodyWithSecondBlockThatFailsSaysWhichBlockIsMissing(t *testing.T) {
	failingTranslate := func(english string) (string, error) { return "", errors.New("claude down") }

	body, err := BuildBodyWithSecondBlock(BodyInput{}, "", "ja", failingTranslate)
	if err != nil {
		t.Fatal(err)
	}

	if risk := riskSection(body); risk != "- no ja block (translation failed)\n" {
		t.Fatalf("got %q, want only the missing ja block", risk)
	}
}

func TestBuildBodyWithSecondBlockKeepsThePlanSummaryUnderWhat(t *testing.T) {
	translate := func(english string) (string, error) { return "## What\n리스트를 표시한다", nil }

	body, err := BuildBodyWithSecondBlock(BodyInput{Summary: "show the list"}, "목록을 보여 준다", "ko", translate)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(body, "\n\n---\n\n## What\n목록을 보여 준다") {
		t.Fatalf("want the plan's own sentence under the second ## What, got:\n%s", body)
	}
}
