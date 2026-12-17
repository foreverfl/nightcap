package plan

// Mark is the reading mark before a PR's type: how much a person reads before the PR is merged.
type Mark string

const (
	MarkNone     Mark = ""         // no mark yet, so a night run skips the PR and lint reports it
	MarkNightcap Mark = "nightcap" // 📄 nightcap builds it at night; a person reads the PR and merges
	MarkPerson   Mark = "person"   // 👤 a person does this PR by hand
)

// Emoji returns the mark as a plan writes it, such as "📄"; MarkNone returns "".
func (mark Mark) Emoji() string {
	for emoji, known := range marks {
		if known == mark {
			return emoji
		}
	}
	return ""
}

// PR is one "## mark type: title (slug)" line of a plan; it becomes one branch and one PR.
type PR struct {
	Mark    Mark
	Type    string // feat, fix, test, docs, refactor or chore
	Title   string
	Slug    string   // branch is Type + "/" + Slug
	Summary string   // first plain line under the ## line, used as the PR body's first sentence
	Commits []Commit // open "- [ ]" commits only
}

// IsPerson reports whether a person does this PR by hand, so a night run never takes it.
func (planPR PR) IsPerson() bool {
	return planPR.Mark == MarkPerson
}

// CheckedTitles returns the titles of the commits with HasTest set, the ones a night run takes.
func (planPR PR) CheckedTitles() []string {
	var titles []string
	for _, commit := range planPR.Commits {
		if commit.HasTest {
			titles = append(titles, commit.Title)
		}
	}
	return titles
}

// Commit is one open "- [ ]" under a PR; it becomes one commit.
type Commit struct {
	Repo    string // from the title's "[repo/area]" tag, e.g. "blog-v2"; empty without a tag
	Area    string // from the same tag, e.g. "back"; empty without a tag
	Title   string // the title with the tag taken off
	Body    string // the checkbox line, tag taken off, plus its indented lines, fences included
	HasTest bool   // test: has a command for Area, so a night run may take it; set by run, never by Parse
}

// Meta is the plan file's frontmatter: which repo the plan runs in and how its commits are tested.
type Meta struct {
	Repo           string       `yaml:"repo"`            // a leading "~/" is expanded to the home folder
	Base           string       `yaml:"base"`            // branch the bottom PR goes into, such as staging; "main" when left out
	Test           TestCommands `yaml:"test"`            // shell command that proves a commit, such as make check
	Ready          TestCommands `yaml:"ready"`           // shell command that must pass before the run starts, such as a curl to the dev server
	Protected      []string     `yaml:"protected"`       // contract file globs the agent may add but not edit or delete
	Dependencies   []string     `yaml:"dependencies"`    // dependency file globs the agent may not touch
	ScreenshotsDir string       `yaml:"screenshots_dir"` // folder the e2e test leaves its screenshots in, such as web/test-results
}

// TestCommands is the frontmatter's test: one command for every area, or one command per area.
type TestCommands struct {
	All    string            // test: make check
	ByArea map[string]string // test: {back: cargo test, front: npm test}
}
