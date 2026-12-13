package update

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const installCommand = "curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh"

// Run downloads install.sh from main and runs it, so the latest release replaces ~/.local/bin/nightcap.
// install.sh's output goes straight to stdout and stderr, then one line says whether currentVersion changed.
// It fails when curl or install.sh exits non-zero, or the installed binary cannot print its version.
func Run(currentVersion string, stdout, stderr io.Writer) error {
	command := exec.Command("sh", "-c", installCommand)
	command.Stdout = stdout
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		return err
	}
	installedVersion, err := readInstalledVersion()
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, describeUpdate(currentVersion, installedVersion))
	return nil
}

// readInstalledVersion runs ~/.local/bin/nightcap version and returns its tag: "nightcap v0.1.13" → "v0.1.13".
func readInstalledVersion() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	// "~/.local/bin/nightcap version" prints "nightcap v0.1.13\n"
	output, err := exec.Command(filepath.Join(home, ".local", "bin", "nightcap"), "version").Output()
	if err != nil {
		return "", fmt.Errorf("read installed version: %w", err)
	}
	return strings.TrimPrefix(strings.TrimSpace(string(output)), "nightcap "), nil
}

// describeUpdate returns the line printed after install: "nightcap v0.1.13 is already the latest" when nothing changed,
// "updated nightcap v0.1.12 → v0.1.13" otherwise.
func describeUpdate(previousVersion, installedVersion string) string {
	if previousVersion == installedVersion {
		return fmt.Sprintf("nightcap %s is already the latest", installedVersion)
	}
	return fmt.Sprintf("updated nightcap %s → %s", previousVersion, installedVersion)
}
