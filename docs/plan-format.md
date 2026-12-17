# Plan format

nightcap reads the markdown files you pass to `nightcap run`, one after another. See `examples/plan.md` for a full one.

- Each file has its own frontmatter. When a commit in one file is not accepted, nightcap leaves that file there and goes on to the next; a usage limit ends the night.
- PRs that change the same file belong in one plan file. When two files name the same path on WHERE, `nightcap run` does not start and `nightcap lint` prints `both change`.

## Frontmatter

```yaml
---
repo: ~/workspace/apps-web/notes
base: main
test:
  back: go vet ./... && go test ./...
  front: cd web && npm test && npx playwright test
ready:
  front: curl -sf -o /dev/null http://localhost:3000
protected: ["*.hurl", "*_test.go", "Makefile"]
dependencies: [go.mod, go.sum]
---
```

- All four keys are required; write `[]` for a list you want empty.
- `repo`: the repo the night works in.
- `base` (optional): the branch the PRs go into, `main` when left out. The night runs `git fetch origin` first and cuts each new branch from `origin/<base>`, so PRs merged on GitHub are in it even when the local branch was not pulled. A PR stacked on an open PR above it starts from that PR's branch instead.
- `test`: the command every commit must pass, run in the repo folder.
  - One line (`test: make check`) runs for every commit.
  - Lines per area run for the commits tagged with that area. A commit whose area has no line is skipped and the run prints `skip  <title>: no test command for area <area>`.
- `ready` (optional): a command that must pass before the run starts, written the same way as `test`. For each area tonight's commits are in, nightcap runs that area's command once in the repo folder. When one fails, the run prints `nightcap: run: not ready: <area>: <command>` and ends before it touches a branch.
- `protected`: contract files the agent may add but not edit or delete.
- `dependencies`: dependency files the agent may not touch.
- `screenshots_dir` (optional): the folder the e2e test leaves its screenshots in, from the repo root, such as `web/test-results`. Without it no screenshot goes into the PR. See Screenshots below.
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
  - `📄`: `nightcap:read-pr`. The body and the risk list are enough
  - `👤`: a person does this PR by hand. nightcap never picks it
- The night skips `👤` and builds the `📄` PRs from the top down. A `👤` PR that a `📄` below it needs goes above the first `📄`.
- What nightcap notices at night (outside WHERE, a migration) goes into the risk list, never into the label.
- A PR without a mark is skipped, and `nightcap lint` prints it as `no mark:`.
- `type` is one of `feat`, `fix`, `test`, `docs`, `refactor`, `chore`.
- The branch is `type/slug` and the PR title is `type: title`.
- The first plain line under the `##` line becomes the first sentence of the PR body.
- A `##` line without a known type or a `(slug)` is skipped, together with the commits under it.

## `- [ ]` = one commit

```markdown
- [ ] [notes/back] add a note
  - BEFORE `POST /notes` answers 404, so a note goes in only by hand in the database
  - AFTER  `POST /notes` with `{"text": "milk"}` answers 201, and `GET /notes` shows `milk` first
  - WHAT   save a note from a JSON body and answer 201
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   go test ./internal/note passes
```

- A commit is a `- [ ]` line plus every indented line under it, fences included.
- The title starts with a `[repo/area]` tag. `area` is one of `front`, `back`, `cli`, `sql`, `infra`, `config`, `docs`, `test`, `none`, and picks the `test` line that runs. A commit without a tag is printed by `nightcap lint` as `no tag:`.
- The whole commit text is handed to the agent as it is.
- `BEFORE` and `AFTER` are the first two lines: what the user meets today, and what they meet once the commit lands, with real values. The agent sees only this commit, so it reads the intent from these two lines.
- `- [x]` commits are done and skipped.
- `DONE` tells the agent when the commit is finished. nightcap does not read it: a night run takes a commit when `test:` has a command for its area, and never takes a `none` commit.
- `WHERE` lists the files the commit may touch; a change outside them goes into the PR's risk list.

## Screenshots

```markdown
- [ ] [blog-v2/front] show the rank table on the home page
  - WHERE  web/src/pages/index.astro, web/e2e/home.spec.ts
  - DONE   npx playwright test e2e/home.spec.ts passes
```

- A green commit's screenshot goes into the PR body under `## Screens` when all three hold:
  - the commit's area is `front`
  - the frontmatter has `screenshots_dir`
  - `WHERE` names a spec file (`*.spec.ts`)
- The picture moves in two steps:
  - nightcap takes `<screenshots_dir>/<spec name>-*/test-finished-1.png`, e.g. `web/test-results/home-*/test-finished-1.png` for `home.spec.ts`
  - it pushes it to the `nightcap-screens` branch of the same repo as `<repo folder>/<slug>/<commit number>.png`, and the PR links to the commit that pushed it
- Set up three things first:
  - `screenshot: "on"` in the Playwright config, so every test leaves `test-finished-1.png`
  - the local site running before you go to bed, so the e2e test has a page to open
  - a `front` line under `test:` that runs the e2e test
- The picture is the screen at the moment the test ends, only the visible height. When what the commit changed sits lower on the page, the test has to scroll to it before it ends.
- Anyone who can see the repo can see the picture.
- When there is no picture the PR simply has none, and a failed push only prints `screenshot: skipped (…)`; either way the night goes on.
