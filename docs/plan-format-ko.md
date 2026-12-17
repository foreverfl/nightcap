# 계획 형식

nightcap은 `nightcap run`에 준 마크다운 파일들을 차례로 읽는다. 전체 예시는 `examples/plan-ko.md`.

- 파일마다 머리말이 따로 있다. 한 파일에서 커밋이 통과하지 못하면 그 파일은 거기까지 하고 다음 파일로 넘어간다. 사용량 한도에 걸리면 그 밤은 끝난다.
- 같은 파일을 고치는 PR은 한 계획 파일 안에 둔다. 두 파일이 WHERE에 같은 경로를 적으면 `nightcap run`은 시작하지 않고, `nightcap lint`가 `both change`를 찍는다.

## 프론트매터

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

- 키 넷은 모두 있어야 한다. 비워 둘 목록은 `[]`로 쓴다.
- `repo`: 밤에 작업할 레포.
- `base`(없어도 됨): PR이 들어갈 브랜치. 안 적으면 `main`. 밤은 먼저 `git fetch origin`을 하고 새 브랜치를 `origin/<base>`에서 딴다. 그래서 로컬 브랜치를 당기지 않았어도 GitHub에서 머지된 PR이 들어 있다. 위의 열린 PR에 쌓는 PR은 그 PR의 브랜치에서 딴다.
- `test`: 커밋마다 통과해야 하는 명령. 레포 폴더에서 돈다.
  - 한 줄(`test: make check`)이면 모든 커밋에 그 명령이 돈다.
  - 영역마다 줄을 나누면 그 영역 태그가 붙은 커밋에 그 줄이 돈다. 영역에 줄이 없는 커밋은 건너뛰고, 실행 화면에 `skip  <제목>: no test command for area <영역>`이 찍힌다.
- `ready`(없어도 됨): 일을 시작하기 전에 통과해야 하는 명령. `test`와 같은 모양으로 쓴다. 오늘 돌릴 커밋의 영역마다 그 영역의 명령을 레포 폴더에서 한 번씩 돌린다. 하나라도 실패하면 `nightcap: run: not ready: <영역>: <명령>`을 찍고, 브랜치를 건드리기 전에 끝난다.
- `protected`: 에이전트가 더할 수는 있지만 고치거나 지울 수 없는 계약 파일.
- `dependencies`: 에이전트가 건드릴 수 없는 의존성 파일.
- `screenshots_dir`(없어도 됨): e2e 테스트가 그림을 남기는 폴더. 레포 루트부터 쓴다. 예: `web/test-results`. 없으면 PR에 그림이 실리지 않는다. 아래 「화면 그림」 참고.
- `protected` · `dependencies`의 패턴이 파일에 맞는 규칙:
  - `/`가 없으면: 어느 폴더에 있든 파일 이름. `*_test.go`는 `internal/feed/feed_test.go`를 잡는다
  - `/`가 있으면: 레포 루트부터의 경로 전체
  - `*`: 폴더 하나. `services/*/Cargo.toml`은 `services/rust/Cargo.toml`을 잡고, `services/rust/src/main.rs`는 안 잡는다
  - `**`: 폴더 몇 개든. `services/**/*_test.go`는 `services/` 밑 어느 깊이의 테스트 파일이든 잡는다

## `##` = PR 하나

```markdown
## 📄 feat: 메모 목록과 추가 (notes-api)

HTTP로 메모를 보고 더할 수 있게 해서, 웹 화면이 부를 곳을 만든다.
```

- PR은 `## 표시 type: 제목 (slug)` 꼴의 줄이다. `###`도 같게 읽지만 `##`가 기본이다.
- 표시는 합치기 전에 사람이 얼마나 읽을지다. PR 라벨은 표시 그대로 붙는다:
  - `📄`: `nightcap:read-pr`. 본문과 위험 목록만 보면 된다
  - `👤`: 사람이 손으로 하는 PR. nightcap은 고르지 않는다
- 밤은 `👤`를 건너뛰고 `📄`만 위에서부터 만든다. 밑의 `📄`가 기대는 `👤`는 첫 `📄` 위로 올린다.
- 밤에 걸린 것(WHERE 밖 · 마이그레이션)은 라벨이 아니라 위험 목록에 적힌다.
- 표시가 없는 PR은 건너뛰고, `nightcap lint`가 `no mark:`로 찍는다.
- `type`은 `feat` · `fix` · `test` · `docs` · `refactor` · `chore` 중 하나다.
- 브랜치는 `type/slug`, PR 제목은 `type: 제목`이 된다.
- `##` 줄 밑 첫 일반 문장이 PR 본문의 첫 문장이 된다.
- 알려진 type이나 `(slug)`가 없는 `##` 줄은 그 밑의 커밋과 함께 건너뛴다.

## `- [ ]` = 커밋 하나

```markdown
- [ ] [notes/back] 메모 추가하기
  - BEFORE `POST /notes`가 404라서, 메모는 DB에 손으로만 넣을 수 있다
  - AFTER  `POST /notes`에 `{"text": "우유"}`를 보내면 201이고, `GET /notes` 맨 앞에 `우유`가 있다
  - WHAT   JSON 본문으로 받은 메모를 저장하고 201로 답한다
  - WHERE  internal/note/handler.go, internal/note/store.go
  - DONE   go test ./internal/note 통과
```

- 커밋은 `- [ ]` 줄과 그 밑의 들여쓴 줄 전부다. 펜스도 포함한다.
- 제목은 `[repo/영역]` 태그로 시작한다. 영역은 `front` · `back` · `cli` · `sql` · `infra` · `config` · `docs` · `test` · `none` 중 하나이고, 어느 `test` 줄이 돌지를 정한다. 태그가 없는 커밋은 `nightcap lint`가 `no tag:`로 찍는다.
- 커밋 글 전체가 그대로 에이전트에게 넘어간다.
- `BEFORE` · `AFTER`는 맨 앞 두 줄이다. 쓰는 사람이 지금 겪는 것과 이 커밋이 들어간 뒤 겪는 것을 실제 값으로 적는다. 에이전트는 이 커밋만 보므로 의도를 이 두 줄에서 읽는다.
- `- [x]` 커밋은 끝난 것이라 건너뛴다.
- `DONE`은 에이전트에게 커밋이 언제 끝나는지 알려 준다. nightcap은 이 줄을 읽지 않는다: 야간 실행은 `test:`에 그 커밋 영역의 명령이 있으면 집어 가고, `none` 커밋은 집지 않는다.
- `WHERE`는 커밋이 건드려도 되는 파일 목록이다. 그 밖의 파일을 고치면 PR 위험 칸에 적힌다.

## 화면 그림

```markdown
- [ ] [blog-v2/front] 첫 화면에 순위 표를 보인다
  - WHERE  web/src/pages/index.astro, web/e2e/home.spec.ts
  - DONE   npx playwright test e2e/home.spec.ts 통과
```

- 초록이 된 커밋의 그림은 셋이 다 맞을 때 PR 본문의 `## Screens` 밑에 실린다:
  - 커밋의 영역이 `front`다
  - 프론트매터에 `screenshots_dir`이 있다
  - `WHERE`에 spec 파일(`*.spec.ts`)이 있다
- 그림은 두 단계로 옮겨진다:
  - nightcap이 `<screenshots_dir>/<spec 이름>-*/test-finished-1.png`를 집는다. `home.spec.ts`면 `web/test-results/home-*/test-finished-1.png`
  - 같은 레포의 `nightcap-screens` 브랜치에 `<레포 폴더>/<slug>/<커밋 번호>.png`로 push하고, PR은 그것을 push한 커밋을 가리킨다
- 미리 해 둘 것 셋:
  - Playwright 설정의 `screenshot: "on"`. 그래야 테스트마다 `test-finished-1.png`가 남는다
  - 자기 전에 띄워 둔 로컬 사이트. e2e 테스트가 열 페이지가 있어야 한다
  - e2e 테스트를 돌리는 `test:`의 `front` 줄
- 그림은 테스트가 끝난 순간의 화면이고, 눈에 보이는 높이만 찍힌다. 커밋이 바꾼 곳이 페이지 아래에 있으면, 테스트가 끝나기 전에 거기까지 스크롤해야 한다.
- 그림은 레포를 볼 수 있는 사람 모두에게 보인다.
- 그림이 없으면 PR에 그림이 없을 뿐이고, push에 실패하면 `screenshot: skipped (…)`만 찍힌다. 어느 쪽이든 그 밤은 계속된다.
