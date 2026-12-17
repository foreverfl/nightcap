package lint

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// oneLintPlan is the smallest plan lint passes: one typed PR with one commit that has a test.
func oneLintPlan() string {
	return "## 📄 feat: a (b)\n" +
		"- [ ] [blog-v2/back] read the docs\n" +
		"  - DONE  go test ./... passes\n"
}

// runLint writes plan to a temp file, runs lint on it, and returns its error and stdout.
func runLint(t *testing.T, plan string) (error, string) {
	t.Helper()
	planPath := filepath.Join(t.TempDir(), "commit-bot.md")
	if err := os.WriteFile(planPath, []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	err := Run([]string{planPath}, &stdout)
	return err, stdout.String()
}

func TestLintTwoPlanFilesThatChangeOneFileFails(t *testing.T) {
	dir := t.TempDir()
	var planPaths []string
	for _, slug := range []string{"menu1", "menu2"} {
		planText := strings.Join([]string{
			"## 📄 feat: " + slug + " (" + slug + ")",
			"- [ ] [blog-v2/back] change a",
			"  - WHERE web/a.ts",
		}, "\n") + "\n"
		planPath := filepath.Join(dir, slug+".md")
		if err := os.WriteFile(planPath, []byte(planText), 0o644); err != nil {
			t.Fatal(err)
		}
		planPaths = append(planPaths, planPath)
	}

	var stdout bytes.Buffer
	err := Run(planPaths, &stdout)

	want := "both change web/a.ts: " + planPaths[0] + ", " + planPaths[1] + "\n"
	if err == nil || !strings.HasSuffix(stdout.String(), want) {
		t.Fatalf("want an error and the line %q last, got %v %q", want, err, stdout.String())
	}
}

func TestLintPlanWithoutTypedPRFails(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "## 📄 feat: a (b)", "## cmd", 1))
	if err == nil || stdout != "no PR with type: slug\n" {
		t.Fatalf("want an error and the no-PR line, got %v %q", err, stdout)
	}
}

func TestLintCommitWhoseAreaHasNoTestCommandFails(t *testing.T) {
	frontmatter := strings.Join([]string{
		"---",
		"test: {front: npm test}",
		"---",
	}, "\n") + "\n"
	err, stdout := runLint(t, frontmatter+oneLintPlan())
	want := strings.Join([]string{
		"PR: feat: a (b)",
		"  no test command for area back: read the docs",
		"    add back: <command> under test: in the frontmatter",
	}, "\n") + "\n"
	if err == nil || stdout != want {
		t.Fatalf("want an error and %q, got %v %q", want, err, stdout)
	}
}

func TestLintIgnoresTheWordsInDONE(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "go test ./... passes", "swift test passes", 1))
	if err != nil || stdout != "PR: feat: a (b)\n" {
		t.Fatalf("want no error and %q, got %v %q", "PR: feat: a (b)\n", err, stdout)
	}
}

func TestLintPassesACommitTaggedWithAKnownArea(t *testing.T) {
	err, stdout := runLint(t, oneLintPlan())
	if err != nil || stdout != "PR: feat: a (b)\n" {
		t.Fatalf("want no error and %q, got %v %q", "PR: feat: a (b)\n", err, stdout)
	}
}

func TestLintCommitWithoutATagFails(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "[blog-v2/back] ", "", 1))
	want := strings.Join([]string{
		"PR: feat: a (b)",
		"  no tag: read the docs",
		"    start the title with [repo/area], area one of: front, back, cli, sql, infra, config, docs, test, none",
	}, "\n") + "\n"
	if err == nil || stdout != want {
		t.Fatalf("want an error and %q, got %v %q", want, err, stdout)
	}
}

func TestLintCommitWithAnUnknownAreaFails(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "[blog-v2/back]", "[blog-v2/api]", 1))
	want := strings.Join([]string{
		"PR: feat: a (b)",
		"  unknown area api: read the docs",
		"    area must be one of: front, back, cli, sql, infra, config, docs, test, none",
	}, "\n") + "\n"
	if err == nil || stdout != want {
		t.Fatalf("want an error and %q, got %v %q", want, err, stdout)
	}
}

func TestLintPrintsAPersonPRAsPerson(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "## 📄 feat:", "## 👤 feat:", 1))
	if err != nil || stdout != "person: feat: a (b)\n" {
		t.Fatalf("want no error and %q, got %v %q", "person: feat: a (b)\n", err, stdout)
	}
}

func TestLintPRWithoutAMarkFails(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "📄 ", "", 1))
	want := strings.Join([]string{
		"no mark: feat: a (b)",
		"    put 📄 after ##, or 👤 for a PR a person does: ## 📄 feat: a (b)",
	}, "\n") + "\n"
	if err == nil || stdout != want {
		t.Fatalf("want an error and %q, got %v %q", want, err, stdout)
	}
}

func TestLintWherePathWithASpaceFails(t *testing.T) {
	err, stdout := runLint(t, strings.Replace(oneLintPlan(), "  - DONE", "  - WHERE (blog-v2) a b/\n  - DONE", 1))
	want := strings.Join([]string{
		"PR: feat: a (b)",
		"  WHERE path not readable: a b/",
		"    write it from the repo root, without spaces, ~, a leading / or ..",
	}, "\n") + "\n"
	if err == nil || stdout != want {
		t.Fatalf("want an error and %q, got %v %q", want, err, stdout)
	}
}
