---
repo: ~/workspace/apps-web/notes
base: main
test: make check
ready: curl -sf -o /dev/null http://localhost:3000
protected: ["*.hurl", "*_test.go", "Makefile"]
dependencies: [go.mod, go.sum]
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

## 👤 chore: 한 쪽에 보일 개수 정하기 (page-size)

사람이 정한다. nightcap은 👤 PR을 고르지 않는다.

- [ ] [notes/none] 한 쪽에 보일 개수 정하기
  - BEFORE 목록 화면이 메모를 한 번에 전부 보인다
  - AFTER  목록 화면이 여기 적힌 개수만큼 보인다
  - WHAT   한 쪽에 메모를 몇 개 보일지 정한다
  - WHERE  이 파일
  - DONE   숫자 하나를 여기 적는다. 사람이 한다
