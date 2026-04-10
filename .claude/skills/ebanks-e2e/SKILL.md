---
name: ebanks-e2e
description: Build, start the server, run a full E2E test battery against all HTTP endpoints with edge cases, then generate a pass/fail report. Use after wiring main.go or before final validation.
---

# ebanks-e2e

Build the binary, start the server, run a comprehensive E2E test battery via curl against all endpoints, kill the server, and produce a detailed report. Do not modify any source file.

## Setup

```bash
# 1. Build
go build -o /tmp/ebanx-api .

# 2. Pick a free port to avoid conflicts
PORT=9876

# 3. Start server in background
PORT=$PORT /tmp/ebanx-api &
SERVER_PID=$!
sleep 1

# 4. Verify server is up
curl -sf http://localhost:$PORT/reset -X POST > /dev/null || {
  echo "FATAL: server failed to start"
  kill $SERVER_PID 2>/dev/null
  rm /tmp/ebanx-api
  exit 1
}
```

## Test Battery

Run every test case below sequentially using curl. For each test, capture:
- HTTP status code (`-w "%{http_code}"`)
- Response body (`-s`)
- Content-Type header (`-w "%{content_type}"`)

Compare actual vs expected. Record PASS or FAIL per test.

### Group 1 — Reset

| # | Request | Expected Status | Expected Body |
|---|---------|----------------|---------------|
| 1.1 | `POST /reset` | 200 | `OK` |

### Group 2 — Balance (empty state)

| # | Request | Expected Status | Expected Body |
|---|---------|----------------|---------------|
| 2.1 | `GET /balance?account_id=1234` | 404 | `0` |
| 2.2 | `GET /balance?account_id=` | 404 | `0` |
| 2.3 | `GET /balance?account_id=nonexistent` | 404 | `0` |

### Group 3 — Deposit

Reset state before this group: `POST /reset`

| # | Request Body | Expected Status | Expected Body (JSON) |
|---|-------------|----------------|---------------------|
| 3.1 | `{"type":"deposit","destination":"100","amount":10}` | 201 | `{"destination":{"id":"100","balance":10}}` |
| 3.2 | `{"type":"deposit","destination":"100","amount":10}` (same again) | 201 | `{"destination":{"id":"100","balance":20}}` |
| 3.3 | `{"type":"deposit","destination":"200","amount":0}` (zero amount) | 201 | `{"destination":{"id":"200","balance":0}}` |
| 3.4 | `{"type":"deposit","destination":"300","amount":100}` (new account, large) | 201 | `{"destination":{"id":"300","balance":100}}` |

After deposits, verify balances:

| # | Request | Expected Status | Expected Body |
|---|---------|----------------|---------------|
| 3.5 | `GET /balance?account_id=100` | 200 | `20` |
| 3.6 | `GET /balance?account_id=200` | 200 | `0` |
| 3.7 | `GET /balance?account_id=300` | 200 | `100` |

### Group 4 — Withdraw

Reset state, then deposit 50 to "100": `POST /reset` + deposit

| # | Request Body | Expected Status | Expected Body |
|---|-------------|----------------|---------------|
| 4.1 | `{"type":"withdraw","origin":"999","amount":10}` (non-existing) | 404 | `0` |
| 4.2 | `{"type":"withdraw","origin":"100","amount":5}` | 201 | `{"origin":{"id":"100","balance":45}}` (JSON) |
| 4.3 | `{"type":"withdraw","origin":"100","amount":45}` (drain to zero) | 201 | `{"origin":{"id":"100","balance":0}}` (JSON) |
| 4.4 | `GET /balance?account_id=100` | 200 | `0` |

### Group 5 — Transfer

Reset state, deposit 100 to "100": `POST /reset` + deposit

| # | Request Body | Expected Status | Expected Body |
|---|-------------|----------------|---------------|
| 5.1 | `{"type":"transfer","origin":"999","destination":"100","amount":10}` (origin missing) | 404 | `0` |
| 5.2 | `{"type":"transfer","origin":"100","destination":"300","amount":15}` | 201 | `{"origin":{"id":"100","balance":85},"destination":{"id":"300","balance":15}}` (JSON) |
| 5.3 | `GET /balance?account_id=100` | 200 | `85` |
| 5.4 | `GET /balance?account_id=300` | 200 | `15` |
| 5.5 | `{"type":"transfer","origin":"100","destination":"100","amount":10}` (self-transfer) | 201 | verify origin id=100 in response (JSON) |
| 5.6 | `GET /balance?account_id=100` after self-transfer | 200 | `85` (unchanged) |

### Group 6 — EBANX Official Sequence

Reset, then run the exact 9-step EBANX sequence from SPECS.md:

1. `POST /reset` → 200 `OK`
2. `GET /balance?account_id=1234` → 404 `0`
3. `POST /event {"type":"deposit","destination":"100","amount":10}` → 201, dest id=100 bal=10
4. `POST /event {"type":"deposit","destination":"100","amount":10}` → 201, dest id=100 bal=20
5. `GET /balance?account_id=100` → 200 `20`
6. `POST /event {"type":"withdraw","origin":"200","amount":10}` → 404 `0`
7. `POST /event {"type":"withdraw","origin":"100","amount":5}` → 201, origin id=100 bal=15
8. `POST /event {"type":"transfer","origin":"100","destination":"300","amount":15}` → 201, origin id=100 bal=0, dest id=300 bal=15
9. `POST /event {"type":"transfer","origin":"200","destination":"300","amount":15}` → 404 `0`

### Group 7 — Edge Cases

Reset before each sub-test as needed.

| # | Description | Request | Expected Status | Expected Body |
|---|------------|---------|----------------|---------------|
| 7.1 | Deposit then withdraw full amount | deposit 50 to "A", withdraw 50 from "A" | 201 | origin bal=0 |
| 7.2 | Multiple deposits accumulate | deposit 1 to "X" x5 | 201 | bal=5 on last |
| 7.3 | Transfer creates destination | deposit 10 to "A", transfer 5 from "A" to "NEW" | 201 | dest id=NEW bal=5 |
| 7.4 | Balance after reset is gone | deposit 100 to "A", reset, GET /balance?account_id=A | 404 | `0` |
| 7.5 | Transfer non-existing origin does NOT create destination | transfer 10 from "NOPE" to "DEST", GET /balance?account_id=DEST | 404 | `0` |
| 7.6 | Large amount operations | deposit 999999 to "BIG", withdraw 1 from "BIG" | 201 | bal=999998 |

## Teardown

```bash
kill $SERVER_PID 2>/dev/null
wait $SERVER_PID 2>/dev/null
rm -f /tmp/ebanx-api
```

## Report Format

After all tests, output this report:

```
# E2E Test Report

**Date:** YYYY-MM-DD HH:MM
**Server:** localhost:$PORT
**Total:** N tests | P passed | F failed

## Results by Group

### Group 1 — Reset (N/N passed)
- 1.1 POST /reset ................ PASS
...

### Group 2 — Balance (N/N passed)
...

(repeat for all groups)

## Failed Tests (if any)

### Test X.Y — <description>
- Expected: status=NNN body=<expected>
- Actual:   status=NNN body=<actual>

## Summary

PASS — All N tests passed.
(or)
FAIL — F of N tests failed. See details above.
```

## Hard Rules

- Do not modify any source file
- Do not skip tests — run every single one
- Kill the server process even if tests fail
- Compare JSON bodies field-by-field (ignore key ordering and trailing newlines)
- For plain-text bodies, compare exact string (trim trailing newline)
- If the server crashes mid-test, report which test caused the crash and stop
- If the build fails, report the compiler error and stop immediately
