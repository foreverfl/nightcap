package events

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Event is one line of a run's runs/<date>/<start time>/events.jsonl: something that happened during that nightcap run.
type Event struct {
	Kind       string    `json:"kind"` // run_start, run_end, commit_start, round, test, verdict, blocked or pr_open
	At         time.Time `json:"at"`
	PR         string    `json:"pr,omitempty"`          // the slug of the plan's ## line: one ## is one PR
	Commit     string    `json:"commit,omitempty"`      // the title of its - [ ] line: one - [ ] is one commit
	Round      int       `json:"round,omitempty"`       // which round of the commit, from 1
	Seconds    int       `json:"seconds,omitempty"`     // how long claude took on a round
	SessionID  string    `json:"session_id,omitempty"`  // claude's session, on a round
	Turns      int       `json:"turns,omitempty"`       // claude's turns on a round
	CacheWrite int       `json:"cache_write,omitempty"` // input tokens a round wrote to the prompt cache
	CacheRead  int       `json:"cache_read,omitempty"`  // input tokens a round read from the prompt cache
	Output     int       `json:"output,omitempty"`      // output tokens on a round
	CostUSD    float64   `json:"cost_usd,omitempty"`    // a round's cost at API prices
	Result     string    `json:"result,omitempty"`      // a test's green or red; a verdict's green, read-code or red
	Reason     string    `json:"reason,omitempty"`      // why a run ended early, or why a verdict went red
	URL        string    `json:"url,omitempty"`         // the PR a pr_open line opened
}

// Append adds event to the file at path as one JSON line, creating the file and its folder when missing.
func Append(path string, event Event) error {
	line, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
