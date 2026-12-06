# Plan format

nightcap reads the one markdown file you pass to `nightcap run`. See `examples/plan.md` for a full one.

## Frontmatter

```yaml
---
repo: ~/workspace/apps-web/notes
test:
  back: go vet ./... && go test ./...
  front: cd web && npm test && npx playwright test
protected: ["*.hurl", "*_test.go", "Makefile"]
dependencies: [go.mod, go.sum]
---
```

- All four keys are required; write `[]` for a list you want empty.
- `repo`: the repo the night works in.
- `test`: the command every commit must pass, run in the repo folder.
  - One line (`test: make check`) runs for every commit.
  - Lines per area run for the commits tagged with that area. A commit whose area has no line is skipped and the run prints `skip  <title>: no test command for area <area>`.
- `protected`: contract files the agent may add but not edit or delete.
- `dependencies`: dependency files the agent may not touch.
- How a `protected` or `dependencies` pattern matches a file:
  - Without `/`: the file name in any folder. `*_test.go` catches `internal/feed/feed_test.go`
  - With `/`: the whole path from the repo root
  - `*`: one folder. `services/*/Cargo.toml` catches `services/rust/Cargo.toml`, not `services/rust/src/main.rs`
  - `**`: any number of folders. `services/**/*_test.go` catches a test file at any depth under `services/`

## `##` = one PR

```markdown
## 📄 feat: list and add notes (notes-api)

Notes can be listed and added over HTTP, so the web page has something to call.
```

- A PR is the line `## mark type: title (slug)`. A `###` line is read the same way, but `##` is the convention.
- The mark says how much a person reads before merging, and the PR label follows it as written:
  - `🤖`: `nightcap:auto`. GitHub auto-merge is turned on, so the PR merges once the required checks pass. For PRs that only add contract and test files
  - `📄`: `nightcap:read-pr`. The body and the risk list are enough
  - `👤`: a person does this PR by hand. nightcap never picks it
- What nightcap notices at night (outside WHERE, a migration) goes into the risk list, never into the label.
- A PR without a mark is skipped, and `nightcap lint` prints it as `no mark:`.
- `type` is one of `feat`, `fix`, `test`, `docs`, `refactor`, `chore`.
- The branch is `type/slug` and the PR title is `type: title`.
- The first plain line under the `##` line becomes the first sentence of the PR body.
- A `##` line without a known type or a `(slug)` is skipped, together with the commits under it.

## `- [ ]` = one commit

```markdown
- [ ] [notes/back] add a note
  - WHAT  save a note from a JSON body and answer 201
  - WHERE internal/note/handler.go, internal/note/store.go
  - DONE  go test ./internal/note passes
```

- A commit is a `- [ ]` line plus every indented line under it, fences included.
- The title starts with a `[repo/area]` tag. `area` is one of `front`, `back`, `cli`, `sql`, `infra`, `config`, `docs`, `test`, `none`, and picks the `test` line that runs. A commit without a tag is printed by `nightcap lint` as `no tag:`.
- The whole commit text is handed to the agent as it is.
- `- [x]` commits are done and skipped.
- `DONE` names the test that proves the commit: `hurl`, `go test`, `make check`, `cargo test`, `npm test` or `playwright test`.
- A commit whose `DONE` names no test is left for a person; a night run skips it.
- `WHERE` lists the files the commit may touch; a change outside them goes into the PR's risk list.
