package run

import (
	"fmt"
	"strconv"

	"nightcap/internal/client/claude"
)

// buildTokenLine turns one round's counts into "tokens: 11 turns · wrote 50,526 · read 533,232 · out 4,250 · $0.60".
// It returns "" when the round reported no turns, as a fake claude or a cut-off result line does.
func buildTokenLine(result claude.Result) string {
	if result.Turns == 0 {
		return ""
	}
	return fmt.Sprintf("tokens: %d turns · wrote %s · read %s · out %s · $%.2f",
		result.Turns,
		addThousandsCommas(result.CacheWrite),
		addThousandsCommas(result.CacheRead),
		addThousandsCommas(result.Output),
		result.CostUSD,
	)
}

// addThousandsCommas writes a count with a comma every three digits: 533232 → "533,232".
func addThousandsCommas(count int) string {
	digits := strconv.Itoa(count)
	for commaAt := len(digits) - 3; commaAt > 0; commaAt -= 3 {
		digits = digits[:commaAt] + "," + digits[commaAt:]
	}
	return digits
}
