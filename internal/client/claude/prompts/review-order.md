Read the git diff below and write only what goes under `## Review order` in a GitHub PR body. Do not write the heading line (`## Review order`) itself.

Always write the answer in English, even when the diff's comments or strings are in another language.

- First a `### Files` list. One line per changed file: `- path:first changed line (+N -M): what the file is in the project`. This line is the whole file's role, not this change.
  - Under it, one indented line on what this change did to the file and what for, in words a reader who has not opened the diff follows. Name the real thing added or changed (a setting, a function, a column); never `changed the config`.
  - Write every path in full from the repo root. Read the line number from the diff's `@@ … +line,…`; a new file is `:1`.
  - Four or more files that fall into more than one group are split by how each is read, under the labels `Runs`, `Checks`, `Docs` in that order, each with its files' counts added up: `Runs (+131 -12)`. The sum tells the reader how much of the change needs a close read.
    - `Runs`: what runs in production, read closely: handlers, queries, migrations, settings. Order them the way the project's layers run, outermost first: routes → handlers → services → stores.
    - `Checks`: tests and hurl files, read against Runs afterwards.
    - `Docs`: specs, READMEs, rule files, skimmed.
    - A file that holds code and its own tests goes under `Runs`, and its second line says the tests are there.
    - Three files or fewer, or files all in one group: no labels, one flat list.
  - With two or more Shapes, a file that runs carries the Shapes it appears in, between its count and the colon: `services/rust/src/github/store.rs:4 (+29 -6) [Shape 1, 2]: SQL queries behind the /github handlers`. A file in no Shape carries none, and neither do `Checks` and `Docs` files.
- Then one block per data flow this diff adds or changes, titled `### Shape N. <when it runs>: <what it does>`.
- The block body is a text fence, from the outermost entry (the command typed, the route hit) down to the bottom (the external command run, the file or table written).
- One step per line. Every line after the entry line starts with `→ `.
- The entry line holds only the entry, with no description to its right.
- A function the line above calls is indented two spaces. The next thing the same function does stays at the same depth. A return to the caller moves two spaces back.
- Every step is `path function: what it does`. Never write a step with only a function or only a path.
- Flows that start at different moments get separate blocks.
- Under the blocks, a `### Also changed` list, one line each, only for what a person using the product now meets differently when something fails: a message, a status code, a field that is gone or new.
  - Write it as they meet it on a screen or in a command's output. Never name a function, a file or a type.
  - Leave out what happens when things succeed: the PR body already says it above.
  - With nothing to list, leave out the heading too.
- Never write a list of commit hashes.

Example:

### Files

Runs (+18 -1)
- internal/cmd/run/run.go:30 (+6 -1): where `nightcap run` picks tonight's PRs and runs them one by one
  - skips a PR whose state came back MERGED, so a merged PR is not run again at night
- internal/store/state/store.go:41 (+12 -0): reads and writes the night's progress in state.json
  - adds `SavePRStatus`, so the next run reads the PR state instead of asking for it again

Checks (+15 -0)
- internal/store/state/store_test.go:60 (+15 -0): tests for state.json reads and writes
  - saves a MERGED state and reads it back

Docs (+2 -1)
- README.md:88 (+2 -1): the project's front page
  - says a merged PR is skipped at night

### Shape 1. When the run starts: pick tonight's PRs and their base

```text
nightcap run
→ main.go main: on a first argument of run, calls run.Run
  → internal/cmd/run/run.go Run: walks the PRs from the top
    → internal/client/pr/view.go ViewBranch → gh pr view <branch> --json state,url
    → internal/store/state/store.go SavePRStatus: writes the state and URL it got to state.json
  → internal/cmd/run/run.go Run: skips the PR when the state is MERGED
```

### Also changed
- when GitHub cannot be reached, `nightcap run` now ends with `gh pr view: exit status 1` before it touches a branch

diff:
