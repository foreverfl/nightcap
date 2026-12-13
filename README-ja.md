# nightcap

[English](README.md) | [한국어](README-ko.md) | 日本語

夜のあいだに Claude Code で計画ファイルを上から、コミットを一つずつ、PR を一つずつ実装し、朝に人がマージする PR を stack にして残す。

## インストール

```sh
curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh
```

最新リリースを `~/.local/bin/nightcap` に置き、そのフォルダが PATH になければ `~/.zshrc` か `~/.bashrc` に一行足す。特定のリリースは `curl … | NIGHTCAP_VERSION=v0.1.0 sh` のように sh の前に付ける。Go があれば、クローンしたフォルダで `go install .` でもいい。

## エージェントに任せる

たいていはこれ以上読まずにコーディングエージェントに任せる。リポジトリで Claude Code か Codex に次を貼り付ければ、残りは実行ファイルがエージェントに教える:

```text
Install nightcap with `curl -fsSL https://raw.githubusercontent.com/foreverfl/nightcap/main/install.sh | sh`, read `nightcap help` and `nightcap help plan`, then write a plan file for this repo and make `nightcap lint <plan>` pass.
```

## 使い方

```sh
nightcap run ~/work/todolist/blog-v2/commit-bot.md     # 残っているコミットを PR の順にすべて実行する。終わるか、コミットが失敗するか、使用量が上限に達すると止まる
nightcap status ~/work/todolist/blog-v2/commit-bot.md  # 計画のリポジトリと、そのリポジトリの今のブランチを表示する
nightcap lint ~/work/todolist/blog-v2/commit-bot.md    # 夜の実行で使えないものを表示する
nightcap clean                                         # ~/.local/share/nightcap の下の state.json をすべて削除する。次の run はユニットを最初からやり直す。記録とコピーは残る
nightcap init                                          # 設定の例を ~/.config/nightcap/nightcap.yml に書く
nightcap config                                        # そのファイルを $VISUAL か $EDITOR で開く
nightcap update                                        # install.sh と同じ方法で ~/.local/bin/nightcap を最新リリースに置き換える
nightcap version
nightcap help                                          # コマンドを一行に一つずつ表示する
nightcap help plan                                     # 計画ファイルの書き方を表示する
```

`nightcap run` は計画のリポジトリのフォルダで、PR のブランチに切り替えながら直す。だから起動しておいたローカルの画面に、夜に直したものがそのまま見える。リポジトリにコミットしていない変更があれば始めず、終わるとコミットしていない変更を消して、始めたときのブランチに戻る。git が無視するファイル（`.env.local` など）は消さず、始めるたびに下の `ignored/` にコピーを取っておく。

## 設定

### 計画ファイル

計画ファイルはこういう形をしている。[examples/plan.md](examples/plan.md) をコピーして始める。形式の全体は `nightcap help plan` が表示する:

```text
---
repo: ~/workspace/apps-web/notes
test: make check                                 # どのコミットも通らなければならないテスト
protected: ["*.hurl", "*_test.go", "Makefile"]   # エージェントが追加はできても、編集も削除もできない契約ファイル
dependencies: [go.mod, go.sum]                   # エージェントが触れない依存ファイル
---

# メモアプリ — コミット単位

## 📄 feat: メモの一覧と追加 (notes-api)

HTTP でメモを見たり追加したりできるようにして、Web 画面が呼ぶ先を作る。

- [ ] [notes/back] メモの一覧を返す
  - BEFORE `GET /notes` が 404 を返す
  - AFTER  `GET /notes` が 200 を返し、メモ全件を新しい順の JSON で返す
  - WHAT   メモ全件を新しい順の JSON で返す
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   hurl hurl/notes/GET.hurl が緑

- [ ] [notes/back] メモを追加する
  - BEFORE `POST /notes` が 404 なので、メモは DB に手で入れるしかない
  - AFTER  `POST /notes` に `{"text": "牛乳"}` を送ると 201 が返り、`GET /notes` の先頭に `牛乳` がある
  - WHAT   JSON 本文で受け取ったメモを保存し、201 で返す
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   go test ./internal/note が通る
```

### nightcap.yml

`nightcap init` が [examples/nightcap.yml](examples/nightcap.yml) を `~/.config/nightcap/nightcap.yml` に書き、`nightcap config` がそのファイルを開く。このマシンのすべての計画が共有する設定だけを置く。

```yaml
work_start: "09:00"        # 空なら出勤前の制限なし。書くと、この時刻の 5 時間以内には新しい使用量ウィンドウを開かない
limit_session: 80          # 5 時間ウィンドウの使用量がこの % を超えると、新しいコミットを始めない
limit_weekly_all: 80       # 週間の使用量がこの % を超えると、新しいコミットを始めない。リセットの 24 時間以内なら無視
max_turns: 30
max_rounds: 3
webhook: https://discord.com/api/webhooks/…   # Discord か Slack（hooks.slack.com）。夜が終わるとメッセージを一つ、空なら送らない
lang: [en, ja]             # PR 本文: 英語は必ず出て、もう一つ書くと二つ目のブロックになる。既定は [en]
merge_method: rebase       # 🤖 PR の auto-merge の方法: rebase、それ以外は merge。既定は merge
# author_name: "nightcap/<自分の GitHub ID>"                         # 夜のコミットの作成者名、git blame に出る。author_email と一緒に書く
# author_email: "<ボット ID>+<アプリ名>[bot]@users.noreply.github.com"  # ボット ID: gh api 'users/<アプリ名>[bot]' --jq .id
```

`author_name` と `author_email` は夜のコミットの作成者を決める。名前を `nightcap/<自分の GitHub ID>` にすると、`git blame` とエディタに夜に回した人が出る。メールはボットのものを使うので、GitHub では引き続きボットのコミットになる。両方書くか、両方空にする。片方だけだと両方無視され、gitconfig の作成者が使われる。

最初の 🤖 PR の前に、リポジトリで auto-merge を一度オンにする。`merge_method: rebase` なら rebase マージも許可する:

```sh
gh repo edit <owner>/<repo> --enable-auto-merge --enable-rebase-merge
```

### ファイルの場所

nightcap は対象リポジトリにブランチ以外何も書かない。それ以外はすべてここにある:

```text
~/.local/bin/nightcap                       実行ファイル。install.sh と nightcap update がここに置く
~/.config/nightcap/nightcap.yml             設定。nightcap init が作り、nightcap config が開く
~/.local/share/nightcap/<リポジトリのフォルダ名>/
  state.json                                コミットごとの結果。nightcap clean が消す
  runs/261111/231635/                       nightcap run 1 回につき 1 フォルダ、開始時刻が名前
    run.log                                 実行が画面に出した行。朝に読むのはこのファイル
    events.jsonl                            いつ何が起きたか、1 行に JSON 1 つ
    <slug>/commit1-round1.jsonl             コミット 1 つの 1 ラウンドで claude が出した生の出力
  ignored/web/.env.local                    git が無視する単独ファイルのコピー。run を始めるたびに上書きする
```

`XDG_CONFIG_HOME` · `XDG_DATA_HOME` があれば、設定・記録のフォルダはその下に置く。旧バージョンが記録フォルダに残した `logs/` と `runs/<日付>/<時刻>.jsonl` はそのまま残す。

`events.jsonl` には次のことが起きるたびに 1 行ずつ足される。1 ラウンド目で test が失敗し、2 ラウンド目で通ったコミット 1 つならこう残る:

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

- `round` · `test` は、判定が green になるかコミットが止まるまでラウンドごとに繰り返される。`verdict` は `test` が green のときだけ続く。
- `blocked` は、コミットがラウンドを使い切るか同じ失敗を繰り返したときに書かれる。
- `run_end` は、実行が途中で止まったとき `session 85% ≥ 80` のような `reason` を持つ。
