# nightcap

English | [한국어](README-ko.md) | [日本語](README-ja.md)

Runs Claude Code overnight down a plan file, one commit at a time and one PR after another, and leaves the PRs stacked for a person to merge in the morning.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh
```

It puts the latest release in `~/.local/bin/nightcap` and adds that folder to PATH in `~/.zshrc` or `~/.bashrc` when it is missing. `curl … | NIGHTCAP_VERSION=v0.1.0 sh` installs one release instead. With Go, `go install .` in a clone works too.

## Let your agent set it up

Most people hand this to their coding agent instead of reading on. Paste this into Claude Code or Codex in your repo; the binary tells the agent the rest:

```text
Install nightcap with `curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh`, read `nightcap help` and `nightcap help plan`, then write a plan file for this repo and make `nightcap lint <plan>` pass.
```

## Usage

```sh
nightcap run ~/work/todolist/blog-v2/commit-bot.md     # runs every open commit, PR by PR, until nothing is left, a commit fails or usage runs out
nightcap run plan-a.md plan-b.md                       # runs the plan files in turn; a file whose commit fails gives way to the next, a usage limit ends the night
nightcap status ~/work/todolist/blog-v2/commit-bot.md  # prints the plan's repo and the branch it is on
nightcap lint ~/work/todolist/blog-v2/commit-bot.md    # prints what a night run cannot use
nightcap lint plan-a.md plan-b.md                      # the same for each file, then every file two of them name on WHERE
nightcap clean                                         # removes every state.json under ~/.local/share/nightcap, so the next run starts each unit over; logs and copies stay
nightcap init                                          # writes the example config to ~/.config/nightcap/nightcap.yml
nightcap config                                        # opens that file in $VISUAL or $EDITOR
nightcap update                                        # replaces ~/.local/bin/nightcap with the latest release, the same way install.sh does
nightcap version
nightcap help                                          # prints every command, one line each
nightcap help plan                                     # prints how to write a plan file
```

`nightcap run` works in the plan's repo folder, switching to each PR's branch, so the local site you left running shows what the night changed. It does not start when the repo has uncommitted changes, and when it ends it throws away uncommitted changes and switches back to the branch it started on. Files git ignores (such as `.env.local`) are never removed, and each run copies them to `ignored/` below before it starts.

## Setup

### Plan file

A plan file looks like this; copy [examples/plan.md](examples/plan.md) to start. `nightcap help plan` prints the whole format:

```text
---
repo: ~/workspace/apps-web/notes
test: make check                                 # the test every commit must pass
protected: ["*.hurl", "*_test.go", "Makefile"]   # contract files the agent may add but not edit or delete
dependencies: [go.mod, go.sum]                   # dependency files the agent may not touch
---

# notes app — commits

## 📄 feat: list and add notes (notes-api)

Notes can be listed and added over HTTP, so the web page has something to call.

- [ ] [notes/back] list notes
  - BEFORE `GET /notes` answers 404
  - AFTER  `GET /notes` answers 200 with every note as JSON, newest first
  - WHAT   return every note as JSON, newest first
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   hurl hurl/notes/GET.hurl green

- [ ] [notes/back] add a note
  - BEFORE `POST /notes` answers 404, so a note goes in only by hand in the database
  - AFTER  `POST /notes` with `{"text": "milk"}` answers 201, and `GET /notes` shows `milk` first
  - WHAT   save a note from a JSON body and answer 201
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   go test ./internal/note passes
```

### nightcap.yml

`nightcap init` writes [examples/nightcap.yml](examples/nightcap.yml) to `~/.config/nightcap/nightcap.yml`, and `nightcap config` opens it. It holds the settings every plan shares on this machine.

```yaml
work_start: "09:00"        # leave empty for no before-work limit; when set, no new usage window opens within 5h of it
limit_session: 80          # no new commit starts while the 5h window is above this %
limit_weekly_all: 80       # no new commit starts while the weekly % is above this; ignored within 24h of its reset
max_turns: 30
max_rounds: 3
webhook: https://discord.com/api/webhooks/…   # Discord or Slack (hooks.slack.com); one message when the night ends, empty for none
lang: [en]                 # PR body: English, plus one more language as a second block, e.g. [en, ja]
# author_name: "nightcap/<your GitHub id>"                           # name on night commits, shown in git blame; set together with author_email
# author_email: "<bot id>+<app name>[bot]@users.noreply.github.com"  # the bot id: gh api 'users/<app name>[bot]' --jq .id
```

`author_name` and `author_email` set who the night commits are by. With `nightcap/<your GitHub id>` as the name, `git blame` and the editor show who ran the night, while the bot's email keeps the commits the bot's on GitHub. Set both or neither: with only one, both are ignored and the commits use your gitconfig.

### Files

nightcap writes nothing into your repo but the branch. Everything else lives here:

```text
~/.local/bin/nightcap                       the binary; install.sh and nightcap update put it here
~/.config/nightcap/nightcap.yml             settings; nightcap init writes it, nightcap config opens it
~/.local/share/nightcap/<repo folder>/
  state.json                                how each commit ended; nightcap clean removes it
  runs/261111/231635/                       one folder per plan file a run took, named by when it started
    run.log                                 the lines the run printed; read this one in the morning
    events.jsonl                            what happened and when, one JSON line each
    <slug>/commit1-round1.jsonl             claude's raw output for one round of one commit
  ignored/web/.env.local                    copies of the single files git ignores; overwritten each time a run starts
```

`XDG_CONFIG_HOME` and `XDG_DATA_HOME` move the config and data folders when set. Older versions left `logs/` and `runs/<date>/<time>.jsonl` in the data folder; nightcap leaves them as they are.

`events.jsonl` gets one line each time one of these happens. A commit whose test fails on the first round and passes on the second leaves:

```text
{"kind":"run_start","at":"2026-12-13T20:58:52+09:00"}
{"kind":"commit_start","at":"…","pr":"specs-rust","commit":"describe /likes in TypeSpec"}
{"kind":"round","at":"…","pr":"specs-rust","commit":"…","round":1,"seconds":28,"session_id":"dfb19f66-…"}
{"kind":"test","at":"…","pr":"specs-rust","commit":"…","result":"red"}
{"kind":"round","at":"…","pr":"specs-rust","commit":"…","round":2,"seconds":41,"session_id":"dfb19f66-…"}
{"kind":"test","at":"…","pr":"specs-rust","commit":"…","result":"green"}
{"kind":"verdict","at":"…","pr":"specs-rust","commit":"…","result":"green"}
{"kind":"pr_open","at":"…","pr":"specs-rust","commit":"…","url":"https://github.com/foreverfl/blog-v2/pull/156"}
{"kind":"run_end","at":"…"}
```

- `round` and `test` repeat once per round until the verdict is green or the commit is blocked. `verdict` follows only a green `test`.
- `blocked` is written when a commit runs out of rounds or keeps failing the same way.
- `run_end` carries a `reason` when the run stopped early, such as `session 85% ≥ 80`.
