package clean

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithNoStateFileSaysNothingToClean(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var output strings.Builder

	if err := Run(&output); err != nil {
		t.Fatal(err)
	}

	if output.String() != "nothing to clean\n" {
		t.Fatalf("output = %q", output.String())
	}
}

func TestRunRemovesStateFileAndKeepsLogs(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	repoDataDir := filepath.Join(dataHome, "nightcap", "blog-v2")
	if err := os.MkdirAll(filepath.Join(repoDataDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"state.json", "logs/x.log"} {
		if err := os.WriteFile(filepath.Join(repoDataDir, file), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := Run(io.Discard); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(repoDataDir, "state.json")); !os.IsNotExist(err) {
		t.Fatalf("state.json still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repoDataDir, "logs", "x.log")); err != nil {
		t.Fatalf("logs/x.log should stay: %v", err)
	}
}
