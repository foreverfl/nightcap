package claude

import (
	"strings"
	"testing"
)

func TestSplitBeforeAfterTakesBothLines(t *testing.T) {
	answer := strings.Join([]string{
		"Before: the tab is empty",
		"After: the tab shows the feed",
	}, "\n")
	before, after, err := splitBeforeAfter(answer)
	if err != nil || before != "the tab is empty" || after != "the tab shows the feed" {
		t.Fatalf("got %q, %q, %v", before, after, err)
	}
}

func TestSplitBeforeAfterWithoutAnAfterLineFails(t *testing.T) {
	if _, _, err := splitBeforeAfter("Before: the tab is empty"); err == nil {
		t.Fatal("an answer without an After: line should fail")
	}
}
