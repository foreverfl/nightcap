package notify

import (
	"strings"
	"testing"
	"time"

	"nightcap/internal/store/plan"
)

// oneSummary is a run from 23:05 to 03:40 that took one plan file, anime-watch/commit.md, for the whole night with no usage lines.
func oneSummary() Summary {
	start := time.Date(2026, 11, 7, 23, 5, 0, 0, time.Local)
	end := time.Date(2026, 11, 8, 3, 40, 0, 0, time.Local)
	return Summary{
		Start:     start,
		End:       end,
		PlanFiles: []PlanFileSummary{{Name: "anime-watch/commit.md", Start: start, End: end}},
	}
}

func TestMessageWithUsageHasFourLines(t *testing.T) {
	summary := oneSummary()
	summary.PlanFiles[0].Usage = &UsageChange{
		Session: UsageRange{Start: 9, End: 71},
		Weekly:  UsageRange{Start: 38, End: 52},
	}
	want := strings.Join([]string{
		"🌙 nightcap · 23:05 → 03:40",
		"✅ anime-watch/commit.md · 23:05 → 03:40",
		"  ⏳ session 9% → 71%",
		"  📅 weekly  38% → 52%",
	}, "\n")
	if got := Message(summary); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMessageWithoutUsageHasTwoLines(t *testing.T) {
	want := strings.Join([]string{
		"🌙 nightcap · 23:05 → 03:40",
		"✅ anime-watch/commit.md · 23:05 → 03:40",
	}, "\n")
	if got := Message(oneSummary()); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMessageDrawsOneLinePerPR(t *testing.T) {
	summary := oneSummary()
	summary.PlanFiles[0].PRs = []PR{
		{Mark: plan.MarkNightcap, Title: "test: 피드 hurl 파일 (feed-hurl)", Done: 3, Total: 3, URL: "https://github.com/foreverfl/blog-v2/pull/41"},
		{Mark: plan.MarkNightcap, Title: "feat: 검색 (search)", Done: 0, Total: 2, Failure: "red"},
		{Mark: plan.MarkNightcap, Title: "fix: 빈 피드 (empty-feed)", Done: 1, Total: 2, URL: "https://github.com/foreverfl/blog-v2/pull/43"},
	}
	want := strings.Join([]string{
		"🌙 nightcap · 23:05 → 03:40",
		"❌ anime-watch/commit.md · 23:05 → 03:40 · red",
		"",
		"✅ 📄 test: 피드 hurl 파일 (feed-hurl) · 3/3 · open · https://github.com/foreverfl/blog-v2/pull/41",
		"🔴 📄 feat: 검색 (search) · 0/2 · red · no PR",
		"🟡 📄 fix: 빈 피드 (empty-feed) · 1/2 · open · https://github.com/foreverfl/blog-v2/pull/43",
	}, "\n")
	if got := Message(summary); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMessageWithTwoPlanFilesHasOneHeaderAndABlankLineBetweenThem(t *testing.T) {
	summary := oneSummary()
	second := summary.PlanFiles[0]
	second.Name = "github-rank/commit.md"
	summary.PlanFiles = append(summary.PlanFiles, second)
	want := strings.Join([]string{
		"🌙 nightcap · 23:05 → 03:40",
		"✅ anime-watch/commit.md · 23:05 → 03:40",
		"",
		"✅ github-rank/commit.md · 23:05 → 03:40",
	}, "\n")
	if got := Message(summary); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMessageWithTwoPlanFilesEndsWithTheNightsTotalUsage(t *testing.T) {
	summary := oneSummary()
	summary.PlanFiles[0].Usage = &UsageChange{
		Session: UsageRange{Start: 12, End: 41},
		Weekly:  UsageRange{Start: 40, End: 43},
	}
	second := summary.PlanFiles[0]
	second.Name = "github-rank/commit.md"
	second.Usage = &UsageChange{
		Session: UsageRange{Start: 41, End: 80},
		Weekly:  UsageRange{Start: 43, End: 46},
	}
	summary.PlanFiles = append(summary.PlanFiles, second)
	want := strings.Join([]string{
		"total",
		"  ⏳ session 12% → 80%",
		"  📅 weekly  40% → 46%",
	}, "\n")
	if got := Message(summary); !strings.HasSuffix(got, "\n"+want) {
		t.Fatalf("got\n%s\nwant it to end with\n%s", got, want)
	}
}

func TestMessageDrawsASkippedPersonPRAboveTheNightPR(t *testing.T) {
	summary := oneSummary()
	summary.PlanFiles[0].PRs = []PR{
		{Mark: plan.MarkPerson, Title: "feat: A (slug-a)"},
		{Mark: plan.MarkNightcap, Title: "feat: B (slug-b)", Done: 2, Total: 2, URL: "https://github.com/foreverfl/blog-v2/pull/44"},
	}
	want := strings.Join([]string{
		"🌙 nightcap · 23:05 → 03:40",
		"✅ anime-watch/commit.md · 23:05 → 03:40",
		"",
		"⏩ 👤 feat: A (slug-a)",
		"✅ 📄 feat: B (slug-b) · 2/2 · open · https://github.com/foreverfl/blog-v2/pull/44",
	}, "\n")
	if got := Message(summary); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestMessagePutsTheStopReasonOnThePlanFileLine(t *testing.T) {
	summary := oneSummary()
	summary.PlanFiles[0].StopReason = "session 85% ≥ 80"
	want := strings.Join([]string{
		"🌙 nightcap · 23:05 → 03:40",
		"❌ anime-watch/commit.md · 23:05 → 03:40 · session 85% ≥ 80",
	}, "\n")
	if got := Message(summary); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}
