package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nightcap/internal/testsetup"
)

func TestTranslatePlanTextReadsTheArrayOutOfAJSONFence(t *testing.T) {
	folder := t.TempDir()
	fencedAnswer := strings.Join([]string{
		"```json",
		`["show the list"]`,
		"```",
	}, "\n")
	resultLine, err := json.Marshal(map[string]string{
		"type":   "result",
		"result": fencedAnswer,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "result.json"), resultLine, 0o644); err != nil {
		t.Fatal(err)
	}
	fakeClaude := filepath.Join(folder, "claude")
	script := strings.Join([]string{
		"#!/bin/sh",
		`cat "$(dirname "$0")/result.json"`,
	}, "\n")
	if err := os.WriteFile(fakeClaude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NIGHTCAP_CLAUDE", fakeClaude)

	english, err := TranslatePlanText(context.Background(), []string{"목록을 보여 준다"})
	if err != nil {
		t.Fatal(err)
	}

	if len(english) != 1 || english[0] != "show the list" {
		t.Fatalf("got %q, want [show the list]", english)
	}
}

func TestTranslateBodyAsksForTheLanguageByName(t *testing.T) {
	argsPath := testsetup.UseFakeClaudeRecordingArgs(t)

	if _, err := TranslateBody(context.Background(), "## What\nshow the list", "ja"); err != nil {
		t.Fatal(err)
	}

	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "from English into Japanese.") {
		t.Fatalf("args = %q, want the prompt to ask for Japanese", args)
	}
}

func TestTranslateTitleSendsTheInstructionsAndTheTitle(t *testing.T) {
	folder := t.TempDir()
	promptPath := filepath.Join(folder, "prompt.txt")
	fakeClaude := filepath.Join(folder, "claude")
	script := strings.Join([]string{
		"#!/bin/sh",
		`printf '%s' "$2" > "` + promptPath + `"`,
		`echo '{"type":"result","result":"show the real ranking"}'`,
	}, "\n")
	if err := os.WriteFile(fakeClaude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NIGHTCAP_CLAUDE", fakeClaude)

	if _, err := TranslateTitle(context.Background(), "첫 화면이 그날의 실제 순위를 보여준다"); err != nil {
		t.Fatal(err)
	}

	prompt, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatal(err)
	}
	want := translateTitleInstructions + "\n\n" + "첫 화면이 그날의 실제 순위를 보여준다"
	if string(prompt) != want {
		t.Fatalf("prompt = %q, want %q", prompt, want)
	}
}

func TestTakeFirstLineWithoutTypeDropsTheTypeAndTheRest(t *testing.T) {
	answer := strings.Join([]string{
		"feat: scrape the top 25",
		"",
		"I assumed …",
	}, "\n")
	if got := takeFirstLineWithoutType(answer); got != "scrape the top 25" {
		t.Fatalf("got %q, want %q", got, "scrape the top 25")
	}
}
