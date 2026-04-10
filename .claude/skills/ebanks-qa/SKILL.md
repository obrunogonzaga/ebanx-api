---
name: ebanks-qa
description: Run full QA pipeline for ebanks — gofmt, go vet, build, and tests with race detector. Use before committing or after implementing a TASKS.md item.
---

# ebanks-qa

Run the full QA pipeline sequentially. Stop at the first hard failure. Report raw output — do not try to fix anything.

## Pipeline

Execute these steps in order via Bash. Each step must pass before moving to the next.

### 1. gofmt

```bash
gofmt -l .
```

- Pass: empty output
- Fail: any listed file → report the list, stop

### 2. go vet

```bash
go vet ./...
```

- Pass: exit 0, no output
- Fail: report raw output, stop

### 3. Build

```bash
go build -o /tmp/ebanx-api . && rm /tmp/ebanx-api
```

- Pass: binary built and cleaned
- Fail: report compiler output, stop

### 4. Tests with race detector

```bash
go test ./... -race -count=1 -v
```

- Pass: all tests `PASS`, exit 0
- Fail: report the failing test output (last ~50 lines is enough), stop

## Final report

On full success, output exactly:

```
QA pipeline: PASS
- gofmt: clean
- vet: clean
- build: ok
- tests: <N> passed (race detector enabled)
```

On failure at step K, output:

```
QA pipeline: FAIL at step <K> (<name>)

<raw output>
```

## Hard rules

- Do not attempt fixes — only report
- Do not use `-run` or test filters — run everything
- Do not re-run flaky tests automatically — flag them and suggest manual re-run
- Do not modify any file
- If `go.mod` has unexpected external deps, flag it before running tests (violates stdlib-only constraint)
