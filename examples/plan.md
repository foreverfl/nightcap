---
repo: ~/workspace/apps-web/notes
base: main
test: make check
ready: curl -sf -o /dev/null http://localhost:3000
protected: ["*.hurl", "*_test.go", "Makefile"]
dependencies: [go.mod, go.sum]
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

## 👤 chore: pick the page size (page-size)

A person decides this; nightcap never picks a 👤 PR.

- [ ] [notes/none] pick the page size
  - BEFORE the list page shows every note at once
  - AFTER  the list page shows as many notes as the number written here
  - WHAT   decide how many notes one page shows
  - WHERE  this file
  - DONE   a number is written here; done by a person
