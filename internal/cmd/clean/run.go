package clean

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"nightcap/internal/store/path"
)

// Run removes every state.json under nightcap's data folder, whichever repo it belongs to, printing each one.
// Logs, run files and the ignored-file copies stay. It prints "nothing to clean" when there is none.
func Run(stdout io.Writer) error {
	removedStateFiles, err := removeStateFiles(stdout)
	if err != nil {
		return err
	}
	if removedStateFiles == 0 {
		fmt.Fprintln(stdout, "nothing to clean")
	}
	return nil
}

// removeStateFiles removes every ~/.local/share/nightcap/*/state.json without reading it, and returns how many it removed.
func removeStateFiles(stdout io.Writer) (int, error) {
	everyRepoDataDir, err := path.DataDir("*")
	if err != nil {
		return 0, err
	}
	stateFiles, err := filepath.Glob(filepath.Join(everyRepoDataDir, "state.json"))
	if err != nil {
		return 0, err
	}
	for _, stateFile := range stateFiles {
		if err := os.Remove(stateFile); err != nil {
			return 0, err
		}
		fmt.Fprintln(stdout, "removed", stateFile)
	}
	return len(stateFiles), nil
}
