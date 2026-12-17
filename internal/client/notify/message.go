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
	Usage      []UsageLine // empty when no commit ran or /usage could not be read
	PRs        []PR        // one per plan PR the night worked on, in plan order
	StopReason string      // why the run stopped early, such as "session 85% ≥ 80"; empty when it ran to the end
}

// PR is one PR of the plan at the end of the night.
type PR struct {
	Mark        plan.Mark
	Title       string // as the plan writes it, such as "feat: 검색 (search)"
	Done, Total int    // commits ended green out of the PR's commits
	URL         string // the PR link; empty when no PR was opened
	Failure     string // the first commit's result word when nothing ended green: red, blocked or stopped
}

// UsageLine is one /usage limit at the start and the end of the night.
type UsageLine struct {
	Name       string
	Start, End int
}

// usageEmojis marks each /usage limit by its window: session is the 5-hour one, weekly the 7-day one.
var usageEmojis = map[string]string{
	"session": "⏳",
	"weekly":  "📅",
}

// Message builds the morning message: the header, then for each plan file its result line, its usage lines and one line per PR.
func Message(summary Summary) string {
	lines := []string{fmt.Sprintf("🌙 nightcap · %s → %s", summary.Start.Format("15:04"), summary.End.Format("15:04"))}
	for index, planFileSummary := range summary.PlanFiles {
		if index > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, planFileLine(planFileSummary))
		for _, limit := range planFileSummary.Usage {
			lines = append(lines, fmt.Sprintf("  %s %-7s %d%% → %d%%", usageEmojis[limit.Name], limit.Name, limit.Start, limit.End))
		}
		if len(planFileSummary.PRs) > 0 {
			lines = append(lines, "")
		}
		for _, pr := range planFileSummary.PRs {
			lines = append(lines, prLine(pr))
		}
	}
	return strings.Join(lines, "\n")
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

// prLine draws one PR as "<result> <mark> <title> · n/m · <state> · <link>".
func prLine(pr PR) string {
	result, state, link := "✅", "open", pr.URL
	switch {
	case pr.Done == 0:
		result, state, link = "🔴", pr.Failure, "no PR"
	case pr.Done < pr.Total:
		result = "🟡"
	}
	return fmt.Sprintf("%s %s %s · %d/%d · %s · %s", result, pr.Mark.Emoji(), pr.Title, pr.Done, pr.Total, state, link)
}
