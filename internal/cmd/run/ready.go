package run

import (
	"context"
	"fmt"

	"nightcap/internal/client/test"
	"nightcap/internal/store/plan"
)

// checkReady runs ready:'s command in repoDir once for every area a commit tonight could take sits in, such as front → curl -sf http://localhost:3000.
// It fails with "run: not ready: <area>: <command>" for the first command that exits non-zero, and when sh cannot start.
func checkReady(ctx context.Context, repoDir string, meta plan.Meta, planText string) error {
	isCheckedArea := map[string]bool{}
	for _, planPR := range plan.Parse(planText) {
		if planPR.IsPerson() || planPR.Mark == plan.MarkNone {
			continue
		}
		setHasTestFromFrontmatter(planPR, meta.Test)
		for _, commit := range planPR.Commits {
			command, hasReadyCommand := meta.Ready.CommandFor(commit.Area)
			if !commit.HasTest || !hasReadyCommand || isCheckedArea[commit.Area] {
				continue
			}
			isCheckedArea[commit.Area] = true
			result, err := test.Run(ctx, repoDir, command)
			if err != nil {
				return err
			}
			if !result.Green {
				return fmt.Errorf("run: not ready: %s: %s", commit.Area, command)
			}
		}
	}
	return nil
}
