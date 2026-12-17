package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"nightcap/internal/client/awake"
	"nightcap/internal/client/ghapp"
	"nightcap/internal/client/git"
	"nightcap/internal/client/notify"
	"nightcap/internal/client/release"
	"nightcap/internal/rule/usage"
	"nightcap/internal/rule/verdict"
	"nightcap/internal/store/config"
	"nightcap/internal/store/events"
	"nightcap/internal/store/path"
	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
)

// nightRunSettings holds the values one `nightcap run` reads once and keeps until it ends.
type nightRunSettings struct {
	loaded      config.Config // nightcap.yml
	frontmatter plan.Meta     // the plan file's repo, test, protected and dependencies
	statePath   string        // state.json, where each commit's result is kept across runs
	runPath     string        // this run's events file
	planPath    string        // the plan file, where a green commit's line is checked off
}

// Run goes through the plan files in args in order, one after another; a file that ends with a commit not accepted gives way to the next one.
// It ends early only when the usage limit stops a commit or something fails.
// version is this binary's release tag; a newer one on GitHub gets one line before the work starts.
// Cancelling ctx stops claude and the test where they are; the run then ends as it does on Ctrl+C.
// It fails when no plan file is named, two plan files name the same file on WHERE, or a frontmatter leaves a key out, and when the config, git, claude or sh fails.
func Run(ctx context.Context, args []string, version string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("run: name a plan file")
	}
	var planFiles []verdict.PlanFile
	for _, planPath := range args {
		planText, err := os.ReadFile(planPath)
		if err != nil {
			return err
		}
		planFiles = append(planFiles, verdict.PlanFile{Path: planPath, Text: string(planText)})
	}
	// each plan file branches off the base on its own, so two of them changing one file conflict at merge
	if shared := verdict.FindSharedChanges(planFiles); len(shared) > 0 {
		return fmt.Errorf("run: %s both change %s", strings.Join(shared[0].PlanFiles, " and "), shared[0].ChangedFile)
	}
	configPath, err := path.ConfigFile()
	if err != nil {
		return err
	}
	loaded, err := config.Load(configPath)
	if err != nil {
		return err
	}
	if loaded.AppID != 0 && loaded.AppKey != "" {
		jwt, err := ghapp.JWT(loaded.AppID, loaded.AppKey)
		if err != nil {
			return fmt.Errorf("app: %w", err)
		}
		appName, err := ghapp.AppName(ctx, jwt)
		if err != nil {
			return fmt.Errorf("app: %w", err)
		}
		fmt.Fprintf(stdout, "app: %s\n", appName)
	}
	// a failed start only costs the night its sleep guard, so the run goes on
	if keepAwake := awake.Command(runtime.GOOS, os.Getpid()); keepAwake != nil {
		if err := exec.Command(keepAwake[0], keepAwake[1:]...).Start(); err != nil {
			fmt.Fprintln(os.Stderr, "awake:", err)
		}
	}
	for _, noticeLine := range release.NewVersionNotice(ctx, version) {
		fmt.Fprintln(stdout, noticeLine)
	}
	nightStarted := time.Now()
	var planFileSummaries []notify.PlanFileSummary
	// a deferred send still goes out when a plan file fails or Ctrl+C cancels ctx, with the files done so far
	defer func() {
		if len(planFileSummaries) == 0 {
			return
		}
		summary := notify.Summary{Start: nightStarted, End: time.Now(), PlanFiles: planFileSummaries}
		if err := notify.Send(loaded.Webhook, notify.Message(summary)); err != nil {
			fmt.Fprintln(os.Stderr, "notify:", err)
		}
	}()
	for _, planPath := range args {
		isStoppedByUsage, err := runOnePlanFile(ctx, planPath, loaded, stdout, &planFileSummaries)
		if err != nil || isStoppedByUsage {
			return err
		}
	}
	return nil
}

// runOnePlanFile goes down the plan file at planPath PR by PR, running every open commit in its frontmatter's repo folder, until nothing is left or a commit is not accepted.
// It adds what it did to planFileSummaries once it has started; isStoppedByUsage is true when the usage limit stopped a commit, so the plan files after this one should not start.
func runOnePlanFile(ctx context.Context, planPath string, loaded config.Config, stdout io.Writer, planFileSummaries *[]notify.PlanFileSummary) (isStoppedByUsage bool, runErr error) {
	planText, err := os.ReadFile(planPath)
	if err != nil {
		return false, err
	}
	meta, err := plan.ParseMeta(string(planText))
	if err != nil {
		return false, err
	}
	// a key left out reads as nil, while "protected: []" is an empty list that means none
	if meta.Repo == "" || meta.Test.IsEmpty() || meta.Protected == nil || meta.Dependencies == nil {
		return false, errors.New("run: the plan's frontmatter needs repo, test, protected and dependencies")
	}
	isDirty, err := git.HasUncommittedChanges(meta.Repo)
	if err != nil {
		return false, err
	}
	if isDirty {
		return false, fmt.Errorf("run: %s has uncommitted changes", meta.Repo)
	}
	if err := git.Fetch(meta.Repo); err != nil {
		return false, fmt.Errorf("run: git fetch origin: %w", err)
	}
	if err := checkReady(ctx, meta.Repo, meta, string(planText)); err != nil {
		return false, err
	}
	startBranch, err := git.CurrentBranch(meta.Repo)
	if err != nil {
		return false, err
	}
	var pickedPRs []plan.PR // the PRs tonight took, top to bottom
	statePath := ""
	// registered first so it runs last: after the summary below has read the state
	defer func() {
		// only printed, so it never hides the error the run ended with
		if err := git.RestoreBranch(meta.Repo, startBranch); err != nil {
			fmt.Fprintln(os.Stderr, "restore:", err)
			return
		}
		if err := clearPRsCutOffMidway(meta.Repo, statePath, planPath, pickedPRs); err != nil {
			fmt.Fprintln(os.Stderr, "clear:", err)
		}
	}()
	started := time.Now()
	var startUsage usage.Usage // the first /usage read before a commit, so a night that runs nothing never calls claude
	dataDir, err := path.DataDir(meta.Repo)
	if err != nil {
		return false, err
	}
	statePath = filepath.Join(dataDir, "state.json")
	if err := git.CopyIgnoredFiles(meta.Repo, filepath.Join(dataDir, "ignored")); err != nil {
		return false, err
	}
	// one folder per plan file, named by its start: ~/.local/share/nightcap/blog-v2/runs/261108/225500/events.jsonl
	runPath := filepath.Join(dataDir, "runs", started.Format("060102"), started.Format("150405"), "events.jsonl")
	if err := os.MkdirAll(filepath.Dir(runPath), 0o755); err != nil {
		return false, err
	}
	runLogFile, err := os.OpenFile(filepath.Join(filepath.Dir(runPath), "run.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer runLogFile.Close()
	stdout = io.MultiWriter(stdout, runLogFile)
	appendEvent(runPath, events.Event{Kind: "run_start", At: started})
	defer func() {
		*planFileSummaries = append(*planFileSummaries, summarizePlanFile(ctx, planPath, string(planText), statePath, pickedPRs, started, startUsage))
		reason := ""
		if runErr != nil {
			reason = runErr.Error()
		} else if len(pickedPRs) > 0 {
			reason = state.StopReason(statePath, pickedPRs[len(pickedPRs)-1].Slug, started)
		}
		appendEvent(runPath, events.Event{Kind: "run_end", At: time.Now(), Reason: reason})
	}()

	nightRun := nightRunSettings{loaded: loaded, frontmatter: meta, statePath: statePath, runPath: runPath, planPath: planPath}
	// a PR whose commits all ended accepted lets the next pass take the PR below it
	for {
		picked, finished, err := runPR(ctx, stdout, nightRun, planPath, string(planText), &startUsage)
		if picked != nil {
			pickedPRs = append(pickedPRs, *picked)
		}
		if err != nil {
			return false, err
		}
		if picked == nil {
			return false, nil // nothing left to take
		}
		if !finished {
			// a commit saved as "stopped" carries the usage limit's reason; red and blocked carry none
			return state.StopReason(statePath, picked.Slug, started) != "", nil
		}
	}
}

// clearPRsCutOffMidway deletes the local branch and the state of each of pickedPRs that has a red, blocked or stopped commit, and turns its "- [x]" lines in the plan back into "- [ ]",
// so the next night builds that PR again from the base; the repo must already be off those branches.
func clearPRsCutOffMidway(repo, statePath, planPath string, pickedPRs []plan.PR) error {
	if len(pickedPRs) == 0 {
		return nil // the run ended before it took a PR, maybe before statePath was set
	}
	stateJSON, err := state.Load(statePath)
	if err != nil {
		return err
	}
	planText, err := os.ReadFile(planPath)
	if err != nil {
		return err
	}
	planTextToRevise := string(planText)
	// stateJSON.PRs: {"api-client-ready": {"commits": {"add it": {"result": "green"}, "show it": {"result": "blocked"}}}}
	for _, pickedPR := range pickedPRs {
		savedPR := stateJSON.PRs[pickedPR.Slug]
		if !savedPR.IsCutOffMidway() {
			continue
		}
		// savedPR.Commits: {"add it": {"result": "green"}, "show it": {"result": "blocked"}}
		for title, commit := range savedPR.Commits {
			if commit.IsAccepted() {
				planTextToRevise, _ = plan.Uncheck(planTextToRevise, title)
			}
		}
		if err := git.DeleteBranch(repo, pickedPR.Type+"/"+pickedPR.Slug); err != nil {
			return err
		}
		if err := state.DeletePR(statePath, pickedPR.Slug); err != nil {
			return err
		}
	}
	if planTextToRevise == string(planText) {
		return nil
	}
	return os.WriteFile(planPath, []byte(planTextToRevise), 0o644)
}

// appendEvent adds event to the run file; a failed write only prints to stderr, so the log never stops a run.
func appendEvent(path string, event events.Event) {
	if err := events.Append(path, event); err != nil {
		fmt.Fprintln(os.Stderr, "events:", err)
	}
}
