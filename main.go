package main

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"

	"nightcap/internal/cmd/clean"
	"nightcap/internal/cmd/configcmd"
	"nightcap/internal/cmd/initcmd"
	"nightcap/internal/cmd/lint"
	"nightcap/internal/cmd/run"
	"nightcap/internal/cmd/status"
	"nightcap/internal/cmd/update"
	"nightcap/internal/ui/livescreen"
)

// exampleConfig is examples/nightcap.yml, built into the binary so nightcap init works without the repo.
//
//go:embed examples/nightcap.yml
var exampleConfig []byte

// version is the release tag, set at link time with -ldflags "-X main.version=v0.1.0".
var version = "dev"

var usage = strings.Join([]string{
	"nightcap run <plan>     runs every open commit, PR by PR, until nothing is left, a commit fails or usage runs out",
	"nightcap status <plan>  prints the plan's repo and the branch it is on",
	"nightcap lint <plan>    prints what a night run cannot use",
	"nightcap clean          removes every state.json under ~/.local/share/nightcap, so the next run starts each unit over; logs and copies stay",
	"nightcap init           writes the example config to ~/.config/nightcap/nightcap.yml",
	"nightcap config         opens that file in $VISUAL or $EDITOR",
	"nightcap update         replaces ~/.local/bin/nightcap with the latest release, the same way install.sh does",
	"nightcap version        prints the version",
	"nightcap help plan      prints how to write a plan file",
}, "\n") + "\n"

// planFormat is docs/plan-format.md, built into the binary so an agent holding only the binary can learn the plan format.
//
//go:embed docs/plan-format.md
var planFormat []byte

// isHelpRequest reports whether args ask for the command list: "help", "--help" or "-h" first, or "--help" or "-h" after a command.
func isHelpRequest(args []string) bool {
	return slices.Contains([]string{"help", "--help", "-h"}, args[0]) || slices.Contains(args[1:], "--help") || slices.Contains(args[1:], "-h")
}

func main() {
	os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr))
}

// dispatch runs the subcommand named by args[0] and returns the exit code:
// 0 on success, 1 when the subcommand fails, 2 when the command is missing or unknown.
func dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if args[0] == "help" && len(args) > 1 {
		if args[1] != "plan" {
			fmt.Fprint(stderr, usage)
			return 2
		}
		stdout.Write(planFormat)
		return 0
	}
	if isHelpRequest(args) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	var err error
	switch args[0] {
	case "run":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		if isTerminal(stdout) {
			err = livescreen.Run(ctx, func(ctx context.Context, stdout io.Writer) error {
				return run.Run(ctx, args[1:], version, stdout)
			})
		} else {
			err = run.Run(ctx, args[1:], version, stdout)
		}
	case "status":
		err = status.Run(args[1:], stdout)
	case "lint":
		err = lint.Run(args[1:], stdout)
	case "clean":
		err = clean.Run(stdout)
	case "init":
		err = initcmd.Run(exampleConfig, stdout)
	case "config":
		err = configcmd.Run()
	case "update":
		err = update.Run(version, stdout, stderr)
	case "version":
		fmt.Fprintln(stdout, "nightcap", version)
	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(stderr, "nightcap:", err)
		return 1
	}
	return 0
}

// isTerminal reports whether output is a terminal, not a pipe, a file or a test buffer.
func isTerminal(output io.Writer) bool {
	file, ok := output.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
