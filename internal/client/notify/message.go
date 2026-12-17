package notify

import (
	"fmt"
	"strings"
	"time"

	"nightcap/internal/store/plan"
)

// Summary is what one nightcap run did, as the morning message reports it.
type Summary struct {
	Start, End time.Time
	PlanFiles  []PlanFileSummary // one per plan file the run took, in the order given
}

// PlanFileSummary is what the run did with one plan file.
type PlanFileSummary struct {
	Name       string // the plan file's folder and name, such as "anime-watch/commit.md"
	Start, End time.Time
	Usage      *UsageChange // nil when no commit ran or /usage could not be read
	PRs        []PR         // one per plan PR the night worked on, in plan order
	StopReason string       // why the run stopped early, such as "session 85% ≥ 80"; empty when it ran to the end
}

// PR is one PR of the plan at the end of the night.
type PR struct {
	Mark        plan.Mark
	Title       string // as the plan writes it, such as "feat: 검색 (search)"
	Done, Total int    // commits ended green out of the PR's commits
	URL         string // the PR link; empty when no PR was opened
	Failure     string // the first commit's result word when nothing ended green: red, blocked or stopped
}

// UsageChange is how far the two /usage limits moved while nightcap ran.
type UsageChange struct {
	Session UsageRange // the 5-hour window
	Weekly  UsageRange // the 7-day window, all models
}

// UsageRange is one limit's percent used at the start and at the end.
type UsageRange struct {
	Start, End int
}

// usageLines draws usage as "  ⏳ session 12% → 41%" and "  📅 weekly  40% → 43%".
func usageLines(usage UsageChange) []string {
	return []string{
		fmt.Sprintf("  ⏳ session %d%% → %d%%", usage.Session.Start, usage.Session.End),
		fmt.Sprintf("  📅 weekly  %d%% → %d%%", usage.Weekly.Start, usage.Weekly.End),
	}
}

// Message builds the morning message: the header, then for each plan file its result line, its usage lines and one line per PR,
// and with two or more plan files, the night's total usage last.
func Message(summary Summary) string {
	lines := []string{fmt.Sprintf("🌙 nightcap · %s → %s", summary.Start.Format("15:04"), summary.End.Format("15:04"))}
	for index, planFileSummary := range summary.PlanFiles {
		if index > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, planFileLine(planFileSummary))
		if planFileSummary.Usage != nil {
			lines = append(lines, usageLines(*planFileSummary.Usage)...)
		}
		if len(planFileSummary.PRs) > 0 {
			lines = append(lines, "")
		}
		for _, pr := range planFileSummary.PRs {
			lines = append(lines, prLine(pr))
		}
	}
	if len(summary.PlanFiles) > 1 {
		lines = append(lines, totalUsageLines(summary.PlanFiles)...)
	}
	return strings.Join(lines, "\n")
}

// totalUsageLines draws "total" and the usage from the first plan file's start to the last one's end;
// plan files that read no usage are skipped, and none at all gives no lines.
func totalUsageLines(planFileSummaries []PlanFileSummary) []string {
	var firstUsage, lastUsage *UsageChange
	for _, planFileSummary := range planFileSummaries {
		if planFileSummary.Usage == nil {
			continue
		}
		if firstUsage == nil {
			firstUsage = planFileSummary.Usage
		}
		lastUsage = planFileSummary.Usage
	}
	if firstUsage == nil {
		return nil
	}
	totalUsage := UsageChange{
		Session: UsageRange{
			Start: firstUsage.Session.Start,
			End:   lastUsage.Session.End,
		},
		Weekly: UsageRange{
			Start: firstUsage.Weekly.Start,
			End:   lastUsage.Weekly.End,
		},
	}
	return append([]string{"", "total"}, usageLines(totalUsage)...)
}

// planFileLine draws one plan file as "✅ anime-watch/commit.md · 01:03 → 02:10", or with ❌ and why it stopped when a PR is not done:
// the usage limit's reason when there is one, else the first unfinished PR's result word, such as "red".
func planFileLine(planFileSummary PlanFileSummary) string {
	isFinished := planFileSummary.StopReason == ""
	reason := planFileSummary.StopReason
	for _, pr := range planFileSummary.PRs {
		if pr.Done < pr.Total {
			isFinished = false
			if reason == "" {
				reason = pr.Failure
			}
		}
	}
	line := fmt.Sprintf("%s · %s → %s", planFileSummary.Name, planFileSummary.Start.Format("15:04"), planFileSummary.End.Format("15:04"))
	if isFinished {
		return "✅ " + line
	}
	if reason == "" {
		return "❌ " + line
	}
	return "❌ " + line + " · " + reason
}

// prLine draws one PR as "<result> <mark> <title> · n/m · <state> · <link>", or a 👤 PR the night skipped as "⏩ 👤 <title>".
func prLine(pr PR) string {
	if pr.Mark == plan.MarkPerson {
		return "⏩ " + pr.Mark.Emoji() + " " + pr.Title
	}
	result, state, link := "✅", "open", pr.URL
	switch {
	case pr.Done == 0:
		result, state, link = "🔴", pr.Failure, "no PR"
	case pr.Done < pr.Total:
		result = "🟡"
	}
	return fmt.Sprintf("%s %s %s · %d/%d · %s · %s", result, pr.Mark.Emoji(), pr.Title, pr.Done, pr.Total, state, link)
}
