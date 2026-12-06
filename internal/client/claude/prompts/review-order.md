Read the git diff below and write only what goes under 「## 읽는 순서」 in a GitHub PR body. Do not write the heading line (`## 읽는 순서`) itself.

Always write the answer in Korean. These instructions and the example are in English only because you follow English instructions best; the answer is never in English.

- First a `### Files` list. One line per changed file: `- path:first changed line (+N -M): what the file is in the project`. This line is the whole file's role, not this change.
  - Under it, one indented line on what this change did to the file and what for, in words a reader who has not opened the diff follows. Name the real thing added or changed (a setting, a function, a column); never 「설정을 고쳤다」.
  - Write every path in full from the repo root. Read the line number from the diff's `@@ … +line,…`; a new file is `:1`.
- Then one block per data flow this diff adds or changes, titled `### Shape N. <when it runs>: <what it does>`.
- The block body is a text fence, from the outermost entry (the command typed, the route hit) down to the bottom (the external command run, the file or table written).
- One step per line. Every line after the entry line starts with `→ `.
- The entry line holds only the entry, with no description to its right.
- A function the line above calls is indented two spaces. The next thing the same function does stays at the same depth. A return to the caller moves two spaces back.
- Every step is `path function: what it does`. Never write a step with only a function or only a path.
- Flows that start at different moments get separate blocks.
- Under the blocks, a `### Why` list, one line each, only for what no Shape shows: a reason the diff cannot show, the fallback on failure, a rename, test setup.
- Never write a list of commit hashes.

Example:

### Files
- internal/cmd/run/run.go:30 (+6 -1): where `nightcap run` picks tonight's PRs and runs them one by one
  - skips a PR whose state came back MERGED, so a merged PR is not run again at night
- internal/store/state/store.go:41 (+12 -0): reads and writes the night's progress in state.json
  - adds `SavePRStatus`, so the next run reads the PR state instead of asking for it again

### Shape 1. When the run starts: pick tonight's PRs and their base

```text
nightcap run
→ main.go main: on a first argument of run, calls run.Run
  → internal/cmd/run/run.go Run: walks the PRs from the top
    → internal/client/pr/view.go ViewBranch → gh pr view <branch> --json state,url
    → internal/store/state/store.go SavePRStatus: writes the state and URL it got to state.json
  → internal/cmd/run/run.go Run: skips the PR when the state is MERGED
```

### Why
- renames every `dir` to `worktreeDir`; behaviour does not change

diff:
