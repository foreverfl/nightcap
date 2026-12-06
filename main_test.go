package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDispatchVersionPrintsTheBuiltInVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{"version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if stdout.String() != "nightcap dev\n" {
		t.Fatalf("stdout = %q, want %q", stdout.String(), "nightcap dev\n")
	}
}

func TestDispatchHelpPrintsOneLinePerCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{"help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.HasPrefix(stdout.String(), "nightcap run <plan>") {
		t.Fatalf("stdout should start with nightcap run <plan>, got %q", stdout.String())
	}
}

func TestDispatchHelpAfterACommandPrintsTheListInsteadOfRunning(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{"run", "--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if stderr.String() != "" {
		t.Fatalf("stderr should be empty, got %q", stderr.String())
	}
}

func TestDispatchHelpPlanPrintsThePlanFormatDoc(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{"help", "plan"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if firstLine, _, _ := strings.Cut(stdout.String(), "\n"); firstLine != "# Plan format" {
		t.Fatalf("first line = %q, want %q", firstLine, "# Plan format")
	}
}

func TestDispatchUnknownCommandPrintsUsageAndExits2(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := dispatch([]string{"foo"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stderr.String() != usage {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
