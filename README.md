# EBANX Banking API

In-memory banking API supporting account creation, deposits, withdrawals, and transfers. Take-home assignment for EBANX.

## Quick Start

```bash
# Build
go build -o ebanx-api .

# Run (default port 8080)
./ebanx-api

# Run on custom port
PORT=3000 ./ebanx-api

# Test
go test ./...
```

## Architecture

Three-layer clean architecture using only Go stdlib (zero external dependencies).

```
HTTP Request
    |
    v
+----------+     +------------------+     +----------------+
|  Handler  |---->|  AccountService  |---->|  AccountStore  |
|  (HTTP)   |     |  (Business Logic)|     |  (In-Memory)   |
+----------+     +------------------+     +----------------+
    |                                            |
    v                                            v
HTTP Response                             map[string]int
```

Data flows one direction. Handler never touches the store. Service never knows about HTTP.

### Project Structure

```
ebanks/
├── main.go              # Wiring + server start
├── handler/
│   ├── handler.go       # HTTP handlers
│   └── handler_test.go  # Integration tests
├── service/
│   ├── account_service.go      # Business logic
│   └── account_service_test.go
├── store/
│   ├── account_store.go        # Store interface + in-memory impl
│   └── account_store_test.go
├── model/
│   └── model.go         # Domain structs + errors
└── docs/
    ├── PRD.md           # Product requirements
    ├── SPECS.md         # Technical specification
    └── NOTES.md         # Engineering decisions
```

## API Endpoints

| Method | Path | Request | Success | Failure |
|--------|------|---------|---------|---------|
| POST | `/reset` | — | `200` `OK` | — |
| GET | `/balance?account_id={id}` | query param | `200` balance (plain text) | `404` `0` |
| POST | `/event` | JSON body | `201` JSON | `404` `0` |

### Deposit

Creates account if it doesn't exist.

```bash
curl -X POST localhost:8080/event \
  -d '{"type":"deposit", "destination":"100", "amount":10}'
# 201 {"destination": {"id":"100", "balance":10}}
```

### Withdraw

Fails if account doesn't exist.

```bash
curl -X POST localhost:8080/event \
  -d '{"type":"withdraw", "origin":"100", "amount":5}'
# 201 {"origin": {"id":"100", "balance":5}}
```

### Transfer

Debits origin, credits destination. Creates destination if needed. Fails if origin doesn't exist.

```bash
curl -X POST localhost:8080/event \
  -d '{"type":"transfer", "origin":"100", "destination":"300", "amount":15}'
# 201 {"origin": {"id":"100", "balance":0}, "destination": {"id":"300", "balance":15}}
```

### Reset

```bash
curl -X POST localhost:8080/reset
# 200 OK
```

### Balance

```bash
curl localhost:8080/balance?account_id=100
# 200 20
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |

## Documentation

- [`docs/PRD.md`](docs/PRD.md) — Product requirements
- [`docs/SPECS.md`](docs/SPECS.md) — Technical specification
- [`docs/NOTES.md`](docs/NOTES.md) — Engineering decisions and tradeoffs
