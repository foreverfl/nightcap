package verdict

import (
	"slices"

	"nightcap/internal/store/plan"
)

// PlanFile is one plan file handed to nightcap: its path as typed and its text.
type PlanFile struct {
	Path string
	Text string
}

// SharedChange is a file that open night commits in two or more plan files name on their WHERE line.
type SharedChange struct {
	ChangedFile string   // the code file as WHERE writes it, e.g. "web/a.ts"
	PlanFiles   []string // the plan files that name it, in the order given, e.g. ["menu1/commit.md", "menu2/commit.md"]
}

// FindSharedChanges returns the files that the open commits of 📄 PRs in more than one of planFiles name on their WHERE line, for the same repo.
// A file named twice inside one plan file counts once: those PRs stack on each other and do not conflict.
func FindSharedChanges(planFiles []PlanFile) []SharedChange {
	var named []*SharedChange
	namedByRepoFile := map[string]*SharedChange{} // "blog web/a.ts": the repo, a space, the file
	for _, planFile := range planFiles {
		meta, _ := plan.ParseMeta(planFile.Text)
		for _, planPR := range plan.Parse(planFile.Text) {
			if planPR.Mark != plan.MarkNightcap {
				continue
			}
			for _, commit := range planPR.Commits {
				for _, changedFile := range WherePaths(commit.Body) {
					repoFile := meta.Repo + " " + changedFile // "blog web/a.ts"
					sharedChange := namedByRepoFile[repoFile]
					if sharedChange == nil {
						sharedChange = &SharedChange{ChangedFile: changedFile}
						namedByRepoFile[repoFile] = sharedChange
						named = append(named, sharedChange)
					}
					if !slices.Contains(sharedChange.PlanFiles, planFile.Path) {
						sharedChange.PlanFiles = append(sharedChange.PlanFiles, planFile.Path)
					}
				}
			}
		}
	}
	var shared []SharedChange
	for _, sharedChange := range named {
		if len(sharedChange.PlanFiles) > 1 {
			shared = append(shared, *sharedChange)
		}
	}
	return shared
}
