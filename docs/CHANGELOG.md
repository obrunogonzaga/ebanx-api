# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- Task 1 — Project scaffolding: go module `github.com/brunogonzaga/ebanx-api`, directory structure (`handler/`, `service/`, `store/`, `model/`), placeholder `main.go`, initial `README.md`, `.gitignore`.
- Task 2 — Domain models in `model/model.go`: `Event`, `AccountInfo`, `DepositResponse`, `WithdrawResponse`, `TransferResponse`, and `ErrAccountNotFound` sentinel error.
- Task 3 — In-memory account store: `AccountStore` interface (`Get`/`Upsert`/`Reset`/`WithLock`) and `MemoryStore` impl backed by `map[string]int` + `sync.RWMutex`, plus unit tests in `store/account_store_test.go`.
- Task 4 — Account service in `service/account_service.go` (`Reset`/`GetBalance`/`Deposit`/`Withdraw`/`Transfer`) with unit tests. Replaced store `WithLock` with atomic `Transfer(from, to, amount)` to fix reentrant-lock deadlock flagged in `docs/NOTES.md`.
- `ebanks-reviewer` agent (`.claude/agents/ebanks-reviewer.md`) enforcing SPECS.md/PRD.md contracts, Clean Arch layering, HTTP response rules, atomicity, error mapping, stdlib-only, security, performance, per-layer test coverage, and conventional commits.
- `ebanks-qa` skill (`.claude/skills/ebanks-qa/SKILL.md`) running gofmt → vet → build → `go test -race` pipeline, stopping at first failure.
- Task 5 — HTTP handlers in `handler/handler.go`: `HandleReset` (200 "OK"), `HandleBalance` (200 plain text / 404 "0"), `HandleEvent` (deposit/withdraw/transfer with JSON 201 or 404 "0"). Integration tests in `handler/handler_test.go` (10 tests including full EBANX sequence).
- Task 6 — Wired `main.go`: MemoryStore → AccountService → Handler, routes on `http.ServeMux` (Go 1.22 method patterns), PORT env var (default 8080).
- Task 7 — Validated against EBANX Ipkiss test suite (https://ebanx.widia.io). All tests green, no discrepancies found. Deployed via Docker + Traefik on VPS with GitHub Actions CI/CD.
- Task 8 — README with build/run/test instructions, 3-layer architecture diagram, project structure, API endpoint table with curl examples, and configuration reference.
