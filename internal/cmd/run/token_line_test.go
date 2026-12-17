package run

import (
	"testing"

	"nightcap/internal/client/claude"
)

// oneRoundResult is a round with the counts a real night commit reports.
func oneRoundResult() claude.Result {
	return claude.Result{
		Outcome:    claude.Done,
		Turns:      11,
		CacheWrite: 50526,
		CacheRead:  533232,
		Output:     4250,
		CostUSD:    0.6,
	}
}

func TestBuildTokenLine(t *testing.T) {
	want := "tokens: 11 turns · wrote 50,526 · read 533,232 · out 4,250 · $0.60"
	if got := buildTokenLine(oneRoundResult()); got != want {
		t.Fatalf("buildTokenLine = %q, want %q", got, want)
	}
}

func TestBuildTokenLineIsEmptyWithoutTurns(t *testing.T) {
	result := oneRoundResult()
	result.Turns = 0
	if got := buildTokenLine(result); got != "" {
		t.Fatalf("buildTokenLine = %q, want empty", got)
	}
}
