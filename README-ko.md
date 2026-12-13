# nightcap

[English](README.md) | 한국어 | [日本語](README-ja.md)

밤사이 Claude Code로 계획 문서를 위에서부터 커밋 하나씩, PR 하나씩 구현하고, 아침에 사람이 합칠 PR들을 stack으로 쌓아 둔다.

## 설치

```sh
curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh
```

최신 릴리스를 `~/.local/bin/nightcap`에 놓고, PATH에 그 폴더가 없으면 `~/.zshrc`나 `~/.bashrc`에 한 줄을 더한다. 특정 릴리스는 `curl … | NIGHTCAP_VERSION=v0.1.0 sh`처럼 sh 앞에 붙인다. Go가 있으면 클론한 폴더에서 `go install .`도 된다.

## 에이전트에게 맡기기

보통은 더 읽지 않고 코딩 에이전트에게 맡긴다. 레포에서 Claude Code나 Codex에 아래를 붙여 넣으면, 나머지는 실행 파일이 에이전트에게 알려 준다:

```text
Install nightcap with `curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh`, read `nightcap help` and `nightcap help plan`, then write a plan file for this repo and make `nightcap lint <plan>` pass.
```

## 사용법

```sh
nightcap run ~/work/todolist/blog-v2/commit-bot.md     # 열린 커밋을 PR 순서대로 전부 돌린다. 다 끝나거나, 커밋이 실패하거나, 사용량이 차면 멈춘다
nightcap status ~/work/todolist/blog-v2/commit-bot.md  # 계획의 레포와 그 레포의 지금 브랜치를 찍는다
nightcap lint ~/work/todolist/blog-v2/commit-bot.md    # 밤 실행이 쓸 수 없는 것을 찍는다
nightcap clean                                         # ~/.local/share/nightcap 밑의 state.json을 전부 지운다. 다음 run은 유닛을 처음부터 다시 돈다. 기록과 사본은 남는다
nightcap init                                          # 예시 설정을 ~/.config/nightcap/nightcap.yml에 쓴다
nightcap config                                        # 그 파일을 $VISUAL이나 $EDITOR로 연다
nightcap update                                        # install.sh와 같은 방법으로 ~/.local/bin/nightcap을 최신 릴리스로 바꾼다
nightcap version
nightcap help                                          # 명령을 한 줄에 하나씩 찍는다
nightcap help plan                                     # 계획 파일 쓰는 법을 찍는다
```

`nightcap run`은 계획의 레포 폴더에서 PR 브랜치로 바꿔 가며 고친다. 그래서 띄워 둔 로컬 화면에 밤에 고친 것이 그대로 보인다. 레포에 커밋 안 한 변경이 있으면 시작하지 않고, 끝나면 커밋 안 한 변경을 지우고 시작할 때의 브랜치로 돌아간다. git이 무시하는 파일(`.env.local` 같은 것)은 지우지 않고, 시작할 때마다 아래 `ignored/`에 사본을 떠 둔다.

## 설정

### 계획 파일

계획 파일은 이렇게 생겼다. [examples/plan-ko.md](examples/plan-ko.md)를 복사해서 시작한다. 형식 전체는 `nightcap help plan`이 찍는다(한국어판은 [docs/plan-format-ko.md](docs/plan-format-ko.md)):

```text
---
repo: ~/workspace/apps-web/notes
test: make check                                 # 커밋마다 통과해야 하는 테스트
protected: ["*.hurl", "*_test.go", "Makefile"]   # 에이전트가 추가는 해도 고치거나 지우지 못하는 계약 파일
dependencies: [go.mod, go.sum]                   # 에이전트가 건드리지 못하는 의존성 파일
---

# 메모 앱 — 커밋 단위

## 📄 feat: 메모 목록과 추가 (notes-api)

HTTP로 메모를 보고 더할 수 있게 해서, 웹 화면이 부를 곳을 만든다.

- [ ] [notes/back] 메모 목록 돌려주기
  - BEFORE `GET /notes`가 404다
  - AFTER  `GET /notes`가 200이고, 메모 전부를 최신 것부터 JSON으로 돌려준다
  - WHAT   메모 전부를 최신순 JSON으로 돌려준다
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   hurl hurl/notes/GET.hurl 초록

- [ ] [notes/back] 메모 추가하기
  - BEFORE `POST /notes`가 404라서, 메모는 DB에 손으로만 넣을 수 있다
  - AFTER  `POST /notes`에 `{"text": "우유"}`를 보내면 201이고, `GET /notes` 맨 앞에 `우유`가 있다
  - WHAT   JSON 본문으로 받은 메모를 저장하고 201로 답한다
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   go test ./internal/note 통과
```

### nightcap.yml

`nightcap init`이 [examples/nightcap.yml](examples/nightcap.yml)을 `~/.config/nightcap/nightcap.yml`에 쓰고, `nightcap config`가 그 파일을 연다. 이 기계에서 모든 계획이 같이 쓰는 설정만 둔다.

```yaml
work_start: "09:00"        # 비우면 출근 전 제한 없음. 적으면 이 시각 5시간 안에는 새 사용량 창을 열지 않는다
limit_session: 80          # 5시간 창 사용량이 이 % 넘으면 새 커밋을 시작하지 않는다
limit_weekly_all: 80       # 주간 사용량이 이 % 넘으면 새 커밋을 시작하지 않는다. 리셋 24시간 안이면 무시
max_turns: 30
max_rounds: 3
webhook: https://discord.com/api/webhooks/…   # Discord나 Slack(hooks.slack.com). 밤이 끝나면 메시지 하나, 비우면 안 보낸다
lang: [en, ko]             # PR 본문: 영어는 늘 나오고, 하나 더 적으면 둘째 블록이 된다. 기본 [en]
merge_method: rebase       # 🤖 PR이 auto-merge되는 방식: rebase, 아니면 merge. 기본 merge
# author_name: "nightcap/<내 GitHub 아이디>"                         # 밤 커밋의 작성자 이름, git blame에 보인다. author_email과 같이 적는다
# author_email: "<봇 ID>+<앱 이름>[bot]@users.noreply.github.com"   # 봇 ID: gh api 'users/<앱 이름>[bot]' --jq .id
```

`author_name`과 `author_email`은 밤 커밋의 작성자를 정한다. 이름을 `nightcap/<내 GitHub 아이디>`로 적으면 `git blame`과 에디터에 밤에 돌린 사람이 보인다. 이메일은 봇 것을 쓰므로 GitHub에서는 계속 봇의 커밋이다. 둘 다 적거나 둘 다 비운다. 하나만 적으면 둘 다 무시되고 gitconfig의 작성자가 쓰인다.

첫 🤖 PR 전에 레포에서 auto-merge를 한 번 켠다. `merge_method: rebase`면 rebase 머지도 같이 허용한다:

```sh
gh repo edit <owner>/<repo> --enable-auto-merge --enable-rebase-merge
```

### 파일 위치

nightcap은 대상 레포에 브랜치 말고 아무것도 쓰지 않는다. 나머지는 전부 여기에 있다:

```text
~/.local/bin/nightcap                       실행 파일. install.sh와 nightcap update가 여기에 깐다
~/.config/nightcap/nightcap.yml             설정. nightcap init이 만들고 nightcap config가 연다
~/.local/share/nightcap/<레포 폴더 이름>/
  state.json                                커밋마다 어떻게 끝났나. nightcap clean이 지운다
  runs/261111/231635/                       nightcap run 한 번에 폴더 하나, 시작 시각이 이름
    run.log                                 실행이 화면에 찍은 줄. 아침에 읽는 것은 이 파일
    events.jsonl                            언제 무슨 일이 있었나, 한 줄에 JSON 하나
    <slug>/commit1-round1.jsonl             커밋 하나의 한 바퀴에서 claude가 낸 원본
  ignored/web/.env.local                    git이 무시하는 낱개 파일의 사본. run을 시작할 때마다 덮어쓴다
```

`XDG_CONFIG_HOME` · `XDG_DATA_HOME`이 있으면 설정 · 기록 폴더가 그 밑으로 간다. 옛 버전이 기록 폴더에 남긴 `logs/`와 `runs/<날짜>/<시각>.jsonl`은 그대로 둔다.

`events.jsonl`에는 아래 일이 있을 때마다 한 줄씩 붙는다. 첫 바퀴에서 test가 실패하고 둘째 바퀴에서 통과한 커밋 하나면 이렇게 남는다:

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

- `round` · `test`는 판정이 green이 되거나 커밋이 막힐 때까지 바퀴마다 되풀이된다. `verdict`는 `test`가 green일 때만 뒤따른다.
- `blocked`는 커밋이 바퀴를 다 쓰거나 같은 실패를 되풀이할 때 찍힌다.
- `run_end`는 실행이 일찍 멈췄으면 `session 85% ≥ 80` 같은 `reason`을 함께 담는다.
