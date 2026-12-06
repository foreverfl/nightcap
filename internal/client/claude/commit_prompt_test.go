package claude

import (
	"strings"
	"testing"
)

func TestBuildPromptLeavesTheRulesOutOfAResumedSession(t *testing.T) {
	if !strings.Contains(BuildPrompt("add it", "", false), commitRules) {
		t.Fatal("a new session should get the commit rules")
	}
	if strings.Contains(BuildPrompt("add it", "FAIL", true), commitRules) {
		t.Fatal("a resumed session already has the commit rules")
	}
}
