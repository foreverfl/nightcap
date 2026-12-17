package run

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"nightcap/internal/client/claude"
	"nightcap/internal/client/notify"
	"nightcap/internal/rule/usage"
	"nightcap/internal/store/config"
	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
)

// sendNightSummary sends the morning message; a failed send only prints to stderr, so it never changes the run's result.
func sendNightSummary(ctx context.Context, loaded config.Config, planPath, statePath string, pickedPRs []plan.PR, started time.Time, startUsage usage.Usage) {
	ended := time.Now()
	planFileSummary := notify.PlanFileSummary{
		Name:  filepath.Join(filepath.Base(filepath.Dir(planPath)), filepath.Base(planPath)), // "blog/anime-watch/commit.md" → "anime-watch/commit.md"
		Start: started,
		End:   ended,
	}
	for _, pickedPR := range pickedPRs {
		prResult, err := prSummary(statePath, pickedPR)
		if err != nil {
			fmt.Fprintln(os.Stderr, "notify:", err)
			continue
		}
		planFileSummary.PRs = append(planFileSummary.PRs, prResult)
	}
	if len(pickedPRs) > 0 {
		planFileSummary.StopReason = state.StopReason(statePath, pickedPRs[len(pickedPRs)-1].Slug, started)
	}
	if startUsage.Known {
		usageJSON, _ := claude.SpawnUsageCheck(ctx)
		if endUsage, _ := usage.Read(usageJSON); endUsage.Known {
			planFileSummary.Usage = []notify.UsageLine{
				{Name: "session", Start: startUsage.Session.Percent, End: endUsage.Session.Percent},
				{Name: "weekly", Start: startUsage.WeeklyAll.Percent, End: endUsage.WeeklyAll.Percent},
			}
		}
	}
	summary := notify.Summary{
		Start:     started,
		End:       ended,
		PlanFiles: []notify.PlanFileSummary{planFileSummary},
	}
	if err := notify.Send(loaded.Webhook, notify.Message(summary)); err != nil {
		fmt.Fprintln(os.Stderr, "notify:", err)
	}
}

// prSummary returns planPR's line for the morning message, counting green and read-code commits as done.
func prSummary(statePath string, planPR plan.PR) (notify.PR, error) {
	saved, err := state.Load(statePath)
	if err != nil {
		return notify.PR{}, err
	}
	savedPR := saved.PRs[planPR.Slug]
	prResult := notify.PR{
		Mark:  planPR.Mark,
		Title: fmt.Sprintf("%s: %s (%s)", planPR.Type, planPR.Title, planPR.Slug),
		Total: len(planPR.Commits),
		URL:   savedPR.PRURL,
	}
	for _, commit := range planPR.Commits {
		record := savedPR.Commits[commit.Title]
		if record.IsAccepted() {
			prResult.Done++
		} else if record.Result != "" && prResult.Failure == "" {
			prResult.Failure = record.Result
		}
	}
	return prResult, nil
}
