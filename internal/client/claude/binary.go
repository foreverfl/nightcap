package claude

import (
	"context"
	"os"
	"os/exec"
)

// claudeBinary returns the claude to run: $NIGHTCAP_CLAUDE when set, so tests can swap in a fake one, otherwise "claude".
func claudeBinary() string {
	// Test only: tests set NIGHTCAP_CLAUDE to a fake script; a real run leaves it empty.
	if binary := os.Getenv("NIGHTCAP_CLAUDE"); binary != "" {
		return binary
	}
	return "claude"
}

// claudeCommandWithNightcap returns claude with args, its environment marked NIGHTCAP=1 so hooks inside can tell nightcap started it.
func claudeCommandWithNightcap(ctx context.Context, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, claudeBinary(), args...)
	command.Env = append(os.Environ(), "NIGHTCAP=1")
	return command
}
