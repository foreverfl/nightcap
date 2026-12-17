package claude

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Outcome is how one claude round ended, before the test runs.
type Outcome string

const (
	Done        Outcome = "done"
	Blocked     Outcome = "blocked"
	RateLimited Outcome = "rate_limited"
)

// Result is one claude round's outcome and its last message.
type Result struct {
	Outcome    Outcome
	Text       string
	SessionID  string // pass to the next SpawnCommitRound to continue this conversation
	Turns      int
	CacheWrite int // input tokens written to the prompt cache
	CacheRead  int // input tokens read from the prompt cache
	Output     int // output tokens
	CostUSD    float64
}

// ParseResult reads the result JSON that `claude -p` prints: the whole output with json, the last line with stream-json.
func ParseResult(raw []byte) (Result, error) {
	var output struct {
		Type           string  `json:"type"`
		Result         string  `json:"result"`
		SessionID      string  `json:"session_id"`
		APIErrorStatus *int    `json:"api_error_status"`
		NumTurns       int     `json:"num_turns"`
		TotalCostUSD   float64 `json:"total_cost_usd"`
		Usage          struct {
			CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int `json:"cache_read_input_tokens"`
			OutputTokens             int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &output); err != nil || output.Type != "result" {
		return Result{}, fmt.Errorf("claude output is not a result JSON: %.200s", raw)
	}
	result := Result{
		Outcome:    Done,
		Text:       output.Result,
		SessionID:  output.SessionID,
		Turns:      output.NumTurns,
		CacheWrite: output.Usage.CacheCreationInputTokens,
		CacheRead:  output.Usage.CacheReadInputTokens,
		Output:     output.Usage.OutputTokens,
		CostUSD:    output.TotalCostUSD,
	}
	if output.APIErrorStatus != nil && *output.APIErrorStatus == 429 {
		result.Outcome = RateLimited
	} else if strings.HasPrefix(output.Result, "blocked: needs") {
		result.Outcome = Blocked
	}
	return result, nil
}
