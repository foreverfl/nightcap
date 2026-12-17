package run

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nightcap/internal/client/notify"
	"nightcap/internal/store/config"
	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
	"nightcap/internal/testsetup"
)

func TestRunCommitSleepsUntilTheResetAfterARateLimit(t *testing.T) {
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main", repo},
		{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
	} {
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	// the fake answers /usage with session 100% resetting in 2099 and weekly_all 62%, hits the limit on its first round and finishes on the second
	rounds := filepath.Join(t.TempDir(), "rounds")
	fakeClaude := filepath.Join(t.TempDir(), "claude")
	script := strings.Join([]string{
		"#!/bin/sh",
		`if [ "$2" = "/usage" ]; then`,
		`  echo '{"usage_report":{"rate_limits":{"limits":[{"kind":"session","percent":100,"resets_at":"2099-01-01T04:30:00+09:00"},{"kind":"weekly_all","percent":62}]}}}'`,
		"  exit 0",
		"fi",
		"echo x >> " + rounds,
		`if [ "$(wc -l < ` + rounds + `)" -eq 1 ]; then`,
		`  echo '{"type":"result","result":"limit","api_error_status":429}'`,
		"else",
		`  echo '{"type":"result","result":"ok"}'`,
		"fi",
	}, "\n")
	if err := os.WriteFile(fakeClaude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NIGHTCAP_CLAUDE", fakeClaude)
	var sleptUntil time.Time
	realSleep := sleepUntil
	t.Cleanup(func() { sleepUntil = realSleep })
	sleepUntil = func(_ context.Context, wakeAt time.Time) { sleptUntil = wakeAt }

	statePath := filepath.Join(repo, ".nightcap", "state.json")
	nightRun := nightRunSettings{
		loaded:      config.Config{MaxRounds: 3},
		frontmatter: plan.Meta{Repo: repo, Test: plan.TestCommands{All: "true"}},
		statePath:   statePath,
		runPath:     filepath.Join(repo, ".nightcap", "runs", "run.jsonl"),
	}
	commit := plan.Commit{Title: "add it"}
	if err := runCommit(context.Background(), io.Discard, nightRun, repo, "main", "feed", 1, commit); err != nil {
		t.Fatal(err)
	}
	saved, _ := state.Load(statePath)
	got := saved.PRs["feed"].Commits["add it"]
	reset := time.Date(2099, 1, 1, 4, 30, 0, 0, time.FixedZone("JST", 9*60*60))
	if got.Attempts != 2 || got.Result != "green" || !sleptUntil.Equal(reset) {
		t.Fatalf("got %+v, slept until %v; want 2 rounds, green, slept until %v", got, sleptUntil, reset)
	}
	if got.UsageAtLimit == nil || *got.UsageAtLimit != (state.UsageAtLimit{Session: 100, WeeklyAll: 62}) {
		t.Fatalf("usage_at_limit = %+v, want session 100 and weekly_all 62", got.UsageAtLimit)
	}
}

func TestRunStopsWhenTheRepoHasUncommittedChanges(t *testing.T) {
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
	} {
		if output, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	planPath := filepath.Join(t.TempDir(), "commit-bot.md")
	planText := strings.Join([]string{
		"---",
		"repo: " + repo,
		"test: make check",
		"protected: []",
		"dependencies: []",
		"---",
	}, "\n") + "\n"
	if err := os.WriteFile(planPath, []byte(planText), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Run(context.Background(), []string{planPath}, "", io.Discard)
	want := "run: " + repo + " has uncommitted changes"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
}

func TestRunGoesOnToTheNextPlanFileWhenACommitGoesRed(t *testing.T) {
	repo := testsetup.SetUpRepoWithOneCommitPlan(t)
	testsetup.UseFakeClaude(t)
	testsetup.WritePlan(t, repo, "false") // commit-bot.md: its one commit goes red
	secondPlanText := strings.Join([]string{
		"---",
		"repo: " + repo,
		"test: \"true\"",
		`protected: ["*_test.go"]`,
		"dependencies: [go.mod, go.sum]",
		"---",
		"",
		"## 📄 feat: second (second)",
		"",
		"- [ ] show it",
		"  - DONE  go test passes",
	}, "\n") + "\n"
	if err := os.WriteFile("second.md", []byte(secondPlanText), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Run(context.Background(), []string{"commit-bot.md", "second.md"}, "dev", io.Discard); err != nil {
		t.Fatal(err)
	}

	firstPlan, _ := os.ReadFile("commit-bot.md")
	secondPlan, _ := os.ReadFile("second.md")
	if strings.Contains(string(firstPlan), "- [x]") {
		t.Fatalf("the red commit should stay unchecked in commit-bot.md:\n%s", firstPlan)
	}
	if !strings.Contains(string(secondPlan), "- [x] show it") {
		t.Fatalf("the second plan file should run and check off its commit:\n%s", secondPlan)
	}
}

func TestRunDoesNotStartTheNextPlanFileAfterTheUsageLimit(t *testing.T) {
	repo := testsetup.SetUpRepoWithOneCommitPlan(t)
	testsetup.WritePlanAndConfig(t, repo, "true", "limit_session: 80\n")
	// the fake answers /usage with session 90%, over limit_session, and every other call with a result
	fakeClaude := filepath.Join(t.TempDir(), "claude")
	script := strings.Join([]string{
		"#!/bin/sh",
		`if [ "$2" = "/usage" ]; then`,
		`  echo '{"usage_report":{"rate_limits":{"limits":[{"kind":"session","percent":90,"resets_at":"2099-01-01T04:30:00+09:00"},{"kind":"weekly_all","percent":10}]}}}'`,
		"  exit 0",
		"fi",
		`echo '{"type":"result","result":"ok"}'`,
	}, "\n") + "\n"
	if err := os.WriteFile(fakeClaude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NIGHTCAP_CLAUDE", fakeClaude)
	secondPlanText := strings.Join([]string{
		"---",
		"repo: " + repo,
		"test: \"true\"",
		"protected: []",
		"dependencies: []",
		"---",
	}, "\n") + "\n"
	if err := os.WriteFile("second.md", []byte(secondPlanText), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if err := Run(context.Background(), []string{"commit-bot.md", "second.md"}, "dev", &stdout); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(stdout.String(), "second.md") {
		t.Fatalf("the run should end after the usage limit stopped commit-bot.md, got %q", stdout.String())
	}
}

func TestRunDoesNotStartWhenTwoPlanFilesChangeOneFile(t *testing.T) {
	argsPath := testsetup.UseFakeClaudeRecordingArgs(t)
	t.Chdir(t.TempDir())
	for _, slug := range []string{"menu1", "menu2"} {
		planText := strings.Join([]string{
			"---",
			"repo: blog",
			"---",
			"",
			"## 📄 feat: " + slug + " (" + slug + ")",
			"",
			"- [ ] [blog/front] change a",
			"  - WHERE web/a.ts",
		}, "\n") + "\n"
		if err := os.WriteFile(slug+".md", []byte(planText), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	err := Run(context.Background(), []string{"menu1.md", "menu2.md"}, "dev", io.Discard)

	want := "run: menu1.md and menu2.md both change web/a.ts"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
	if _, statErr := os.Stat(argsPath); statErr == nil {
		t.Fatal("claude should not be called when the run does not start")
	}
}

func TestPRSummaryCountsGreenCommitsAndTakesThePRLink(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	if err := state.SaveCommit(statePath, "feed-hurl", "list feeds", state.Commit{Result: "green"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SavePRStatus(statePath, "feed-hurl", "https://github.com/foreverfl/blog-v2/pull/41", "OPEN"); err != nil {
		t.Fatal(err)
	}
	planPR := plan.PR{Mark: plan.MarkNightcap, Type: "test", Title: "피드 hurl 파일", Slug: "feed-hurl",
		Commits: []plan.Commit{{Title: "list feeds"}, {Title: "add a feed"}, {Title: "delete a feed"}}}
	got, err := prSummary(statePath, planPR)
	if err != nil {
		t.Fatal(err)
	}
	want := notify.PR{Mark: plan.MarkNightcap, Title: "test: 피드 hurl 파일 (feed-hurl)", Done: 1, Total: 3, URL: "https://github.com/foreverfl/blog-v2/pull/41"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestClearPRsCutOffMidwayStartsAPRStoppedByTheUsageLimitOver(t *testing.T) {
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main", repo},
		{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init"},
		{"-C", repo, "branch", "feat/first"},
	} {
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	statePath := filepath.Join(t.TempDir(), "state.json")
	if err := state.SaveCommit(statePath, "first", "add it", state.Commit{Result: "green"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SaveCommit(statePath, "first", "show it", state.Commit{Result: "stopped"}); err != nil {
		t.Fatal(err)
	}
	planPath := filepath.Join(t.TempDir(), "commit-bot.md")
	planText := strings.Join([]string{
		"## 📄 feat: first (first)",
		"",
		"- [x] add it (abc1234)",
		"- [ ] show it",
	}, "\n") + "\n"
	if err := os.WriteFile(planPath, []byte(planText), 0o644); err != nil {
		t.Fatal(err)
	}
	pickedPRs := []plan.PR{{Type: "feat", Slug: "first"}}
	if err := clearPRsCutOffMidway(repo, statePath, planPath, pickedPRs); err != nil {
		t.Fatal(err)
	}
	if output, _ := exec.Command("git", "-C", repo, "branch", "--list", "feat/first").Output(); len(output) != 0 {
		t.Fatalf("feat/first should be gone, got %q", output)
	}
	if saved, _ := state.Load(statePath); len(saved.PRs) != 0 {
		t.Fatalf("the state should have no PR left, got %+v", saved.PRs)
	}
	if revised, _ := os.ReadFile(planPath); !strings.Contains(string(revised), "- [ ] add it\n") {
		t.Fatalf("add it should be unchecked, got:\n%s", revised)
	}
}
