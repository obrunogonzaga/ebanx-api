# Tasks — Implementation Plan

## Overview

Each task maps to one commit. Tasks are ordered so every commit compiles and existing tests pass. This gives EBANX a clean step-by-step history to review.

---

## Task 1 — Project Scaffolding

**Commit:** `chore: init project structure and go module`

- [x] `go mod init github.com/brunogonzaga/ebanx-api`
- [x] Create directory structure: `handler/`, `service/`, `store/`, `model/`
- [x] Create empty `main.go` with `package main` and placeholder `func main()`
- [x] Add `README.md` with project title and brief description
- [x] Add `PRD.md`, `SPECS.md`, `tasks.md`

**Verification:** `go build ./...` compiles with no errors.

---

## Task 2 — Domain Models

**Commit:** `feat: add domain models`

- [x] Create `model/model.go`
- [x] Define `Event` struct (input for POST /event)
- [x] Define `AccountInfo` struct (account in responses)
- [x] Define `DepositResponse`, `WithdrawResponse`, `TransferResponse`
- [x] Define `ErrAccountNotFound` sentinel error

**Verification:** `go build ./...` compiles.

---

## Task 3 — In-Memory Store

**Commit:** `feat: add in-memory account store`

- [x] Create `store/account_store.go`
- [x] Define `AccountStore` interface: `Get`, `Upsert`, `Reset`, `WithLock`
- [x] Implement `MemoryStore` with `map[string]int` + `sync.RWMutex`
- [x] `Get` uses `RLock`, `Upsert`/`Reset` use `Lock`
- [x] `WithLock` takes a `func()` and runs it under `Lock`
- [x] Constructor: `NewMemoryStore() *MemoryStore`

**Tests** (`store/account_store_test.go`):
- [x] Get on empty store returns `0, false`
- [x] Upsert then Get returns correct balance
- [x] Upsert overwrites previous value
- [x] Reset clears everything
- [x] WithLock executes function under lock

**Verification:** `go test ./store/...` passes.

---

## Task 4 — Account Service

**Commit:** `feat: add account service with business logic`

- [x] Create `service/account_service.go`
- [x] Constructor receives `store.AccountStore`
- [x] Implement `Reset()` — delegates to store
- [x] Implement `GetBalance(id)` — returns error if not found
- [x] Implement `Deposit(destination, amount)` — creates account if needed
- [x] Implement `Withdraw(origin, amount)` — error if not found
- [x] Implement `Transfer(origin, destination, amount)` — error if origin not found, uses `store.Transfer` for atomicity (per NOTES.md Option 1)

**Tests** (`service/account_service_test.go`):
- [x] Deposit to new account → creates with correct balance
- [x] Deposit to existing account → adds correctly
- [x] Withdraw from non-existing account → `ErrAccountNotFound`
- [x] Withdraw from existing account → subtracts correctly
- [x] Transfer from non-existing origin → `ErrAccountNotFound`
- [x] Transfer success → origin debited, destination credited
- [x] Transfer auto-creates destination
- [x] GetBalance existing → correct value
- [x] GetBalance non-existing → `ErrAccountNotFound`
- [x] Reset → clears all accounts

**Verification:** `go test ./service/... ./store/...` passes.

---

## Task 5 — HTTP Handlers

**Commit:** `feat: add HTTP handlers`

- [x] Create `handler/handler.go`
- [x] Constructor receives `*service.AccountService`
- [x] `HandleReset` → calls service.Reset(), writes `200 "OK"`
- [x] `HandleBalance` → reads `account_id` from query, calls GetBalance
  - Found: `200` + balance as plain text
  - Not found: `404` + `0` as plain text
- [x] `HandleEvent` → decodes JSON body into `model.Event`, switches on `type`:
  - `deposit`: calls Deposit, responds `201` + JSON
  - `withdraw`: calls Withdraw, responds `201` + JSON or `404 0`
  - `transfer`: calls Transfer, responds `201` + JSON or `404 0`

**Tests** (`handler/handler_test.go`):
- [x] Full EBANX test sequence using `httptest.NewRecorder`
- [x] POST /reset → 200, body "OK"
- [x] GET /balance non-existing → 404, body "0"
- [x] POST deposit new account → 201, correct JSON
- [x] POST deposit existing → 201, correct JSON with accumulated balance
- [x] GET /balance existing → 200, correct balance as text
- [x] POST withdraw non-existing → 404, body "0"
- [x] POST withdraw existing → 201, correct JSON
- [x] POST transfer success → 201, correct JSON with both accounts
- [x] POST transfer non-existing origin → 404, body "0"

**Verification:** `go test ./...` all green.

---

## Task 6 — Wire and Run

**Commit:** `feat: wire dependencies and start server`

- [x] In `main.go`:
  - Create `MemoryStore`
  - Create `AccountService` with store
  - Create `Handler` with service
  - Register routes on `http.ServeMux`:
    - `POST /reset` → HandleReset
    - `GET /balance` → HandleBalance
    - `POST /event` → HandleEvent
  - Read `PORT` from env (default `8080`)
  - Start server with `http.ListenAndServe`
- [x] Add log output on startup: `"Server running on :8080"`

**Verification:** `go run main.go` starts, manual curl tests pass.

---

## Task 7 — Manual Validation Against EBANX Suite

**Commit:** `test: validate against EBANX automated test suite`

- [x] Run the server locally
- [x] Point EBANX test suite at `http://localhost:8080`
- [x] Fix any discrepancies (response format, status codes, edge cases)
- [x] All tests green

**Verification:** EBANX automated suite passes.

---

## Task 8 — Documentation

**Commit:** `docs: add setup and usage instructions to README`

- [x] How to build: `go build -o ebanx-api .`
- [x] How to run: `./ebanx-api` or `PORT=3000 ./ebanx-api`
- [x] How to test: `go test ./...`
- [x] Brief architecture description
- [x] API endpoint summary table

**Verification:** Someone can clone, build, run, and test with just the README.

---

## Commit Summary

| # | Message | What changes |
|---|---------|-------------|
| 1 | `chore: init project structure and go module` | Scaffolding, docs |
| 2 | `feat: add domain models` | model/model.go |
| 3 | `feat: add in-memory account store` | store/ + tests |
| 4 | `feat: add account service with business logic` | service/ + tests |
| 5 | `feat: add HTTP handlers` | handler/ + tests |
| 6 | `feat: wire dependencies and start server` | main.go |
| 7 | `test: validate against EBANX automated test suite` | Fixes if any |
| 8 | `docs: add setup and usage instructions to README` | README.md |

---

## Risk Checklist

- [ ] Response body for 404 is literally `0`, not `{"error":"not found"}`
- [ ] Balance response is plain text integer, not JSON
- [ ] POST /reset returns `OK` as plain text, not JSON
- [ ] Transfer does NOT create destination when origin doesn't exist
- [ ] Account IDs are strings, not integers
- [ ] Amount is `int`, never `float64`
- [ ] GET /balance has zero side effects
- [ ] Content-Type headers match what the test suite expects