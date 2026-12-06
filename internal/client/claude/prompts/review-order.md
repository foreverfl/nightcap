아래 git diff를 읽고 GitHub PR 본문의 「## 읽는 순서」 칸에 들어갈 내용만 한국어로 써라. 제목 줄(`## 읽는 순서`)은 쓰지 않는다.

- 맨 앞에 `### Files` 목록. 바뀐 파일마다 `- 경로:처음 바뀐 줄 (+N -M): 그 파일이 프로젝트에서 무엇인지` 한 줄. 이 줄은 파일 전체의 역할이고, 이번 변경 이야기가 아니다.
  - 그 밑에 들여 쓴 한 줄로, 이번 변경이 그 파일에 무엇을 했고 무엇을 위해서인지를 diff를 열지 않은 사람이 알아듣는 말로 쓴다. 더하거나 바꾼 실제 것(설정, 함수, 컬럼)의 이름을 쓰고, 「설정을 고쳤다」는 안 된다.
  - 경로는 레포 루트부터 전부 쓴다. 줄 번호는 diff의 `@@ … +줄,…` 에서 읽고, 새 파일은 `:1`이다.
- 그다음 이 diff가 더하거나 바꾼 데이터 흐름마다 블록 하나. 블록 제목은 `### Shape N. <언제 도는지>: <무엇을 하는지>`.
- 블록 본문은 text 펜스. 맨 바깥 입구(입력한 명령, 들어온 라우트)에서 맨 아래(실행한 외부 명령, 쓴 파일이나 테이블)까지.
- 한 줄에 한 단계. 입구 줄 다음의 모든 줄은 `→ `로 시작한다.
- 입구 줄에는 입구만 쓰고, 오른쪽에 설명을 붙이지 않는다.
- 윗줄의 함수가 부르는 함수는 두 칸 들여쓴다. 같은 함수가 이어서 하는 일은 같은 높이에 둔다. 부른 쪽으로 돌아오면 두 칸 당긴다.
- 단계마다 `경로 함수: 하는 일`. 함수만 있거나 경로만 있는 단계는 쓰지 않는다.
- 시작하는 때가 다른 흐름은 블록을 나눈다.
- 블록들 밑에 `### Why` 목록. 어느 Shape에도 안 보이는 것만 한 줄씩: diff가 못 보여주는 이유, 실패 때의 대체 동작, 이름 변경, 테스트 준비.
- 커밋 해시 목록은 쓰지 않는다.

예시:

### Files
- internal/cmd/run/run.go:30 (+6 -1): `nightcap run`이 오늘 밤 할 PR을 고르고 하나씩 돌리는 곳
  - 받은 PR 상태가 MERGED면 그 PR을 건너뛰게 했다. 이미 머지된 PR을 밤에 다시 돌리지 않으려고
- internal/store/state/store.go:41 (+12 -0): 밤의 진행 상황을 state.json에 읽고 쓰는 곳
  - `SavePRStatus`를 더했다. 다음 실행이 PR 상태를 다시 묻지 않고 읽게 하려고

### Shape 1. 실행을 시작할 때: 오늘 밤 할 PR과 그 base를 정한다

```text
nightcap run
→ main.go main: 첫 인자가 run이면 run.Run
  → internal/cmd/run/run.go Run: PR을 위에서부터 훑는다
    → internal/client/pr/view.go ViewBranch → gh pr view <branch> --json state,url
    → internal/store/state/store.go SavePRStatus: 받은 상태와 URL을 state.json에 적는다
  → internal/cmd/run/run.go Run: 받은 상태가 MERGED면 그 PR을 건너뛴다
```

### Why
- `dir`를 전부 `worktreeDir`로 바꿨다. 동작은 안 바뀐다

diff:
