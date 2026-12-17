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
	"nightcap/internal/store/plan"
	"nightcap/internal/store/state"
)

// summarizePlanFile returns the plan file's part of the morning message: its PR lines, why it stopped and the usage from its first commit to now.
// A PR whose state cannot be read only prints to stderr and is left out.
func summarizePlanFile(ctx context.Context, planPath, statePath string, pickedPRs []plan.PR, started time.Time, startUsage usage.Usage) notify.PlanFileSummary {
	planFileSummary := notify.PlanFileSummary{
		Name:  filepath.Join(filepath.Base(filepath.Dir(planPath)), filepath.Base(planPath)), // "blog/anime-watch/commit.md" → "anime-watch/commit.md"
		Start: started,
		End:   time.Now(),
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
			planFileSummary.Usage = &notify.UsageChange{
				Session: notify.UsageRange{
					Start: startUsage.Session.Percent,
					End:   endUsage.Session.Percent,
				},
				Weekly: notify.UsageRange{
					Start: startUsage.WeeklyAll.Percent,
					End:   endUsage.WeeklyAll.Percent,
				},
			}
		}
	}
	return planFileSummary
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
