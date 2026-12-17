package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nightcap/internal/testsetup"
)

func TestSpawnQuestionAsksForOpus(t *testing.T) {
	argsPath := testsetup.UseFakeClaudeRecordingArgs(t)

	if _, err := spawnQuestion(context.Background(), "test", "say ok"); err != nil {
		t.Fatal(err)
	}

	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "\n--model\nopus\n") {
		t.Fatalf("args = %q, want --model opus", args)
	}
}

func TestSpawnQuestionMarksClaudeAsStartedByNightcap(t *testing.T) {
	fakeClaude := filepath.Join(t.TempDir(), "claude")
	script := strings.Join([]string{
		`#!/bin/sh`,
		`echo "{\"type\":\"result\",\"result\":\"$NIGHTCAP\"}"`,
	}, "\n") + "\n"
	if err := os.WriteFile(fakeClaude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NIGHTCAP_CLAUDE", fakeClaude)

	answer, err := spawnQuestion(context.Background(), "test", "say ok")
	if err != nil {
		t.Fatal(err)
	}

	if answer != "1" {
		t.Fatalf("NIGHTCAP = %q, want 1", answer)
	}
}
