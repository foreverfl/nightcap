<!-- review-order.md의 한국어판. 사람이 읽는 용도이고 에이전트에게는 review-order.md(영어)가 간다. 고칠 때는 둘을 같이 고친다. -->

아래 git diff를 읽고 GitHub PR 본문의 「## 읽는 순서」 칸에 들어갈 내용만 써라. 제목 줄(`## 읽는 순서`)은 쓰지 않는다.

답은 무조건 한국어로 쓴다. 영어판의 지시와 예시가 영어인 것은 에이전트가 영어 지시를 더 잘 따르기 때문일 뿐이고, 답은 절대 영어로 쓰지 않는다.

- 맨 앞에 `### Files` 목록. 바뀐 파일마다 `- 경로:처음 바뀐 줄 (+N -M): 그 파일이 프로젝트에서 무엇인지` 한 줄. 이 줄은 파일 전체의 역할이고, 이번 변경 이야기가 아니다.
  - 그 밑에 들여 쓴 한 줄로, 이번 변경이 그 파일에 무엇을 했고 무엇을 위해서인지를 diff를 열지 않은 사람이 알아듣는 말로 쓴다. 더하거나 바꾼 실제 것(설정, 함수, 컬럼)의 이름을 쓰고, 「설정을 고쳤다」는 안 된다.
  - 경로는 레포 루트부터 전부 쓴다. 줄 번호는 diff의 `@@ … +줄,…` 에서 읽고, 새 파일은 `:1`이다.
  - 파일이 넷 이상이고 둘 이상의 묶음에 걸치면, 읽는 법에 따라 `Runs` · `Checks` · `Docs` 라벨 밑에 이 순서로 나눈다. 라벨마다 그 파일들의 줄 수를 더해 적는다: `Runs (+131 -12)`. 그 합으로 읽는 사람이 꼼꼼히 읽을 양을 먼저 안다.
    - `Runs`: 운영에서 도는 것. 꼼꼼히 읽는다: handler, 쿼리, 마이그레이션, 설정. 프로젝트의 층 순서대로 바깥부터 둔다: 라우트 → handler → service → store.
    - `Checks`: 테스트와 hurl 파일. Runs를 읽은 뒤 맞춰 본다.
    - `Docs`: 스펙, README, 규칙 파일. 훑는다.
    - 코드와 그 테스트가 한 파일에 있으면 `Runs`에 두고, 둘째 줄에 테스트도 거기 있다고 쓴다.
    - 파일이 셋 이하이거나 전부 한 묶음이면 라벨 없이 한 목록으로 쓴다.
  - Shape가 둘 이상이면, 도는 파일에는 그 파일이 나오는 Shape를 줄 수와 콜론 사이에 붙인다: `services/rust/src/github/store.rs:4 (+29 -6) [Shape 1, 2]: /github handler 뒤의 SQL 쿼리`. 어느 Shape에도 없는 파일과 `Checks` · `Docs` 파일에는 붙이지 않는다.
- 그다음 이 diff가 더하거나 바꾼 데이터 흐름마다 블록 하나. 블록 제목은 `### Shape N. <언제 도는지>: <무엇을 하는지>`.
- 블록 본문은 text 펜스. 맨 바깥 입구(입력한 명령, 들어온 라우트)에서 맨 아래(실행한 외부 명령, 쓴 파일이나 테이블)까지.
- 한 줄에 한 단계. 입구 줄 다음의 모든 줄은 `→ `로 시작한다.
- 입구 줄에는 입구만 쓰고, 오른쪽에 설명을 붙이지 않는다.
- 윗줄의 함수가 부르는 함수는 두 칸 들여쓴다. 같은 함수가 이어서 하는 일은 같은 높이에 둔다. 부른 쪽으로 돌아오면 두 칸 당긴다.
- 단계마다 `경로 함수: 하는 일`. 함수만 있거나 경로만 있는 단계는 쓰지 않는다.
- 시작하는 때가 다른 흐름은 블록을 나눈다.
- 블록들 밑에 `### Also changed` 목록. 무언가 실패했을 때 쓰는 사람이 전과 다르게 만나는 것만 한 줄씩 쓴다: 문구, 상태 코드, 빠지거나 생긴 칸.
  - 화면이나 명령의 출력에서 만나는 모습으로 쓴다. 함수 · 파일 · 타입 이름은 쓰지 않는다.
  - 성공했을 때의 모습은 쓰지 않는다: PR 본문의 위쪽이 이미 말한다.
  - 쓸 것이 없으면 제목 줄도 쓰지 않는다.
- 커밋 해시 목록은 쓰지 않는다.

예시:

### Files

Runs (+18 -1)
- internal/cmd/run/run.go:30 (+6 -1): `nightcap run`이 오늘 밤 할 PR을 고르고 하나씩 돌리는 곳
  - 받은 PR 상태가 MERGED면 그 PR을 건너뛰게 했다. 이미 머지된 PR을 밤에 다시 돌리지 않으려고
- internal/store/state/store.go:41 (+12 -0): 밤의 진행 상황을 state.json에 읽고 쓰는 곳
  - `SavePRStatus`를 더했다. 다음 실행이 PR 상태를 다시 묻지 않고 읽게 하려고

Checks (+15 -0)
- internal/store/state/store_test.go:60 (+15 -0): state.json 읽기·쓰기 테스트
  - MERGED 상태를 저장하고 다시 읽어 본다

Docs (+2 -1)
- README.md:88 (+2 -1): 프로젝트 첫 화면
  - 머지된 PR은 밤에 건너뛴다고 적었다

### Shape 1. 실행을 시작할 때: 오늘 밤 할 PR과 그 base를 정한다

```text
nightcap run
→ main.go main: 첫 인자가 run이면 run.Run
  → internal/cmd/run/run.go Run: PR을 위에서부터 훑는다
    → internal/client/pr/view.go ViewBranch → gh pr view <branch> --json state,url
    → internal/store/state/store.go SavePRStatus: 받은 상태와 URL을 state.json에 적는다
  → internal/cmd/run/run.go Run: 받은 상태가 MERGED면 그 PR을 건너뛴다
```

### Also changed
- GitHub에 닿지 않으면 `nightcap run`이 브랜치를 건드리기 전에 `gh pr view: exit status 1`로 끝난다

diff:
