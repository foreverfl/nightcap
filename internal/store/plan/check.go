package plan

import "strings"

// CheckOff returns planText with the one "- [ ]" line whose title, tag taken off, is title turned into "- [x] … (hash · hash)".
// ok is false, and planText comes back as it was, when no line or more than one line has that title.
func CheckOff(planText, title string, hashes []string) (string, bool) {
	lines := strings.Split(planText, "\n")
	var matchingLines []int
	for index, line := range lines {
		taggedTitle, isOpen := strings.CutPrefix(line, "- [ ] ")
		if _, _, lineTitle := splitTag(taggedTitle); isOpen && lineTitle == title {
			matchingLines = append(matchingLines, index)
		}
	}
	if len(matchingLines) != 1 {
		return planText, false
	}
	matched := matchingLines[0]
	lines[matched] = "- [x] " + strings.TrimPrefix(lines[matched], "- [ ] ") + " (" + strings.Join(hashes, " · ") + ")"
	return strings.Join(lines, "\n"), true
}
