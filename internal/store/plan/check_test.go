package plan

import (
	"strings"
	"testing"
)

func TestCheckOffMarksOnlyTheLineWithThatTitle(t *testing.T) {
	planText := strings.Join([]string{
		"## 📄 feat: 홈 화면 피드 (home-feed)",
		"",
		"- [ ] [app/back] add the list endpoint",
		"  - DONE  go test ./internal/feed passes",
		"",
		"- [ ] [app/back] add the detail endpoint",
		"  - DONE  go test ./internal/feed passes",
	}, "\n")

	checked, ok := CheckOff(planText, "add the list endpoint", []string{"abc1234"})

	want := strings.Join([]string{
		"## 📄 feat: 홈 화면 피드 (home-feed)",
		"",
		"- [x] [app/back] add the list endpoint (abc1234)",
		"  - DONE  go test ./internal/feed passes",
		"",
		"- [ ] [app/back] add the detail endpoint",
		"  - DONE  go test ./internal/feed passes",
	}, "\n")
	if !ok || checked != want {
		t.Fatalf("ok = %v, got:\n%s", ok, checked)
	}
}

func TestUncheckTurnsTheLineBackWithoutItsHashes(t *testing.T) {
	planText := strings.Join([]string{
		"- [x] [app/back] add the list endpoint (abc1234 · def5678)",
		"  - DONE  go test ./internal/feed passes",
	}, "\n")

	unchecked, ok := Uncheck(planText, "add the list endpoint")

	want := strings.Join([]string{
		"- [ ] [app/back] add the list endpoint",
		"  - DONE  go test ./internal/feed passes",
	}, "\n")
	if !ok || unchecked != want {
		t.Fatalf("ok = %v, got:\n%s", ok, unchecked)
	}
}
