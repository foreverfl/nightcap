package verdict

import (
	"slices"
	"strings"
	"testing"
)

// onePlanText is a plan for repo blog with one 📄 PR named slug whose one open commit has WHERE web/a.ts.
func onePlanText(slug string) string {
	return strings.Join([]string{
		"---",
		"repo: blog",
		"---",
		"",
		"## 📄 feat: " + slug + " (" + slug + ")",
		"",
		"- [ ] [blog/front] change a",
		"  - WHERE web/a.ts",
	}, "\n") + "\n"
}

func TestFindSharedChangesFindsAFileTwoPlanFilesName(t *testing.T) {
	shared := FindSharedChanges([]PlanFile{
		{Path: "menu1/commit.md", Text: onePlanText("menu1")},
		{Path: "menu2/commit.md", Text: onePlanText("menu2")},
	})
	if len(shared) != 1 || shared[0].ChangedFile != "web/a.ts" || !slices.Equal(shared[0].PlanFiles, []string{"menu1/commit.md", "menu2/commit.md"}) {
		t.Fatalf("got %+v, want web/a.ts changed by menu1/commit.md and menu2/commit.md", shared)
	}
}

func TestFindSharedChangesIgnoresTwoPRsInOnePlanFile(t *testing.T) {
	twoPRs := onePlanText("menu1") + strings.Join([]string{
		"",
		"## 📄 feat: menu2 (menu2)",
		"",
		"- [ ] [blog/front] change a again",
		"  - WHERE web/a.ts",
	}, "\n") + "\n"
	if shared := FindSharedChanges([]PlanFile{{Path: "menu/commit.md", Text: twoPRs}}); len(shared) != 0 {
		t.Fatalf("two PRs in one plan file stack on each other, got %+v", shared)
	}
}
