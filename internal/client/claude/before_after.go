package claude

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
)

//go:embed prompts/before-after.md
var beforeAfterInstructions string

// BeforeAfter asks claude to sum up the finished units' BEFORE and AFTER lines as one scene each for the whole PR.
// It fails when claude fails or its answer lacks a "Before: " or an "After: " line.
func BeforeAfter(ctx context.Context, units string) (before, after string, err error) {
	answer, err := spawnQuestion(ctx, "before and after", beforeAfterInstructions+"\n"+units)
	if err != nil {
		return "", "", err
	}
	return splitBeforeAfter(answer)
}

// splitBeforeAfter turns "Before: the tab is empty\nAfter: the tab shows the feed" into "the tab is empty", "the tab shows the feed".
func splitBeforeAfter(answer string) (before, after string, err error) {
	for line := range strings.SplitSeq(answer, "\n") {
		line = strings.TrimSpace(line)
		if value, isBefore := strings.CutPrefix(line, "Before: "); isBefore {
			before = value
		} else if value, isAfter := strings.CutPrefix(line, "After: "); isAfter {
			after = value
		}
	}
	if before == "" || after == "" {
		return "", "", fmt.Errorf("claude before and after: want a Before: line and an After: line, got %q", answer)
	}
	return before, after, nil
}
