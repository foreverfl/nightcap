package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

var translatePlanTextInstructions = strings.Join([]string{
	"Translate each string of the JSON array below into English. A string already in English comes back as it is.",
	"Keep markdown, code, paths and identifiers as they are.",
	"Reply with only a JSON array of strings, in the same order.",
}, "\n")

// TranslatePlanText asks claude, in one call, for each of texts in English, e.g. ["목록을 보여 준다"] → ["show the list"].
// It fails when claude fails or its answer is not a JSON array of strings.
func TranslatePlanText(ctx context.Context, texts []string) ([]string, error) {
	question, err := json.Marshal(texts)
	if err != nil {
		return nil, err
	}
	answer, err := spawnQuestion(ctx, "translate plan text", translatePlanTextInstructions+"\n\n"+string(question))
	if err != nil {
		return nil, err
	}
	// claude sometimes wraps the array in a ```json fence
	answer = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(answer), "```json"), "```")
	var english []string
	if err := json.Unmarshal([]byte(answer), &english); err != nil {
		return nil, fmt.Errorf("claude translate plan text: %w", err)
	}
	return english, nil
}

// languageNames turns a lang code into the language claude is told to write; a code not here is passed as it is.
var languageNames = map[string]string{
	"ja": "Japanese",
	"ko": "Korean",
}

// TranslateBody asks claude to turn the English PR body into lang, e.g. "ja" → Japanese, keeping the ## headings, code, paths and identifiers.
func TranslateBody(ctx context.Context, english, lang string) (string, error) {
	language, isKnown := languageNames[lang]
	if !isKnown {
		language = lang
	}
	instructions := strings.Join([]string{
		"Translate this GitHub PR body from English into " + language + ".",
		"Keep every line that starts with \"## \" in English, as it is.",
		"Translate every line that starts with \"### \", but keep the words Files and Also changed, and a leading \"Shape N.\", in English.",
		"Keep markdown, code, paths and identifiers as they are.",
		"Reply with the translation only.",
	}, "\n")
	return spawnQuestion(ctx, "translate body", instructions+"\n\n"+english)
}

var translateTitleInstructions = "Translate this PR title from Korean to English as one line like a commit subject, starting with a lowercase verb. Reply with the translation only."

// TranslateTitle asks claude to turn the Korean PR title, without its type, into one English line, e.g. "show the day's real ranking on the first screen".
func TranslateTitle(ctx context.Context, korean string) (string, error) {
	english, err := spawnQuestion(ctx, "translate title", translateTitleInstructions+"\n\n"+korean)
	return takeFirstLineWithoutType(english), err
}

var commitTypes = []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"}

// takeFirstLineWithoutType keeps the first line of claude's answer and drops a leading "feat: "-style type, since the caller adds the plan's own;
// "feat: scrape the top 25\n\nI assumed …" → "scrape the top 25".
func takeFirstLineWithoutType(answer string) string {
	firstLine, _, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	commitType, subject, hasColon := strings.Cut(firstLine, ": ")
	if hasColon && slices.Contains(commitTypes, commitType) {
		return strings.TrimSpace(subject)
	}
	return strings.TrimSpace(firstLine)
}
