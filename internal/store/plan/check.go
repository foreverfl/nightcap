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

// Uncheck undoes CheckOff: the one "- [x] … (hash · hash)" line whose title is title becomes "- [ ] …" again.
// ok is false, and planText comes back as it was, when no line or more than one line has that title.
func Uncheck(planText, title string) (string, bool) {
	lines := strings.Split(planText, "\n")
	var matchingLines []int
	for index, line := range lines {
		checkedLine, isChecked := strings.CutPrefix(line, "- [x] ")
		if _, _, lineTitle := splitTag(cutHashes(checkedLine)); isChecked && lineTitle == title {
			matchingLines = append(matchingLines, index)
		}
	}
	if len(matchingLines) != 1 {
		return planText, false
	}
	matched := matchingLines[0]
	lines[matched] = "- [ ] " + cutHashes(strings.TrimPrefix(lines[matched], "- [x] "))
	return strings.Join(lines, "\n"), true
}

// cutHashes returns checkedLine without the hashes CheckOff put at its end: "add it (abc1234 · def5678)" → "add it".
func cutHashes(checkedLine string) string {
	hashesStart := strings.LastIndex(checkedLine, " (")
	if hashesStart < 0 || !strings.HasSuffix(checkedLine, ")") {
		return checkedLine
	}
	return checkedLine[:hashesStart]
}
