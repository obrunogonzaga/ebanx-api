# SPECS — Technical Specification

## Tech Stack

| Component       | Choice                     | Rationale                                      |
|-----------------|----------------------------|-------------------------------------------------|
| Language        | Go 1.22+                   | Simple, fast, stdlib HTTP is production-grade   |
| HTTP Server     | `net/http` (stdlib)        | No external dependency needed for this scope    |
| Router          | `http.ServeMux`            | Go 1.22 supports method+path patterns natively  |
| Storage         | `map[string]int` + `sync.RWMutex` | In-memory, thread-safe, zero dependencies |
| Testing         | `testing` + `net/http/httptest` | Stdlib covers unit and integration tests    |
| Dependencies    | Zero external              | Entire project uses only Go stdlib              |

## Project Structure

```
ebanx-api/
├── main.go                     # entry point: wiring + server start
├── handler/
│   ├── handler.go              # HTTP handlers
│   └── handler_test.go         # integration tests (HTTP level)
├── service/
│   ├── account_service.go      # business logic
│   └── account_service_test.go # unit tests
├── store/
│   ├── account_store.go        # in-memory store + interface
│   └── account_store_test.go   # store unit tests
├── model/
│   └── model.go                # domain structs
├── go.mod
├── PRD.md
├── SPECS.md
├── tasks.md
└── README.md
```

## Architecture

```
HTTP Request
    │
    ▼
┌──────────┐     ┌──────────────────┐     ┌────────────────┐
│  Handler  │────▶│  AccountService  │────▶│  AccountStore  │
│  (HTTP)   │     │  (Business Logic)│     │  (In-Memory)   │
└──────────┘     └──────────────────┘     └────────────────┘
    │                                            │
    ▼                                            ▼
HTTP Response                             map[string]int
```

**Data flows one direction.** Handler never touches the store directly. Service never knows about HTTP.

## Layer Contracts

### Store Layer — `store.AccountStore`

```go
type AccountStore interface {
    Get(id string) (balance int, exists bool)
    Upsert(id string, balance int)
    Reset()
}
```

**Implementation:** `MemoryStore`

- `accounts map[string]int` — key is account ID, value is balance
- `mu sync.RWMutex` — RLock for Get, Lock for Upsert and Reset
- Get uses `RLock` (concurrent reads allowed)
- Upsert and Reset use `Lock` (exclusive write)

### Service Layer — `service.AccountService`

```go
type AccountService struct {
    store store.AccountStore
}

func NewAccountService(s store.AccountStore) *AccountService

func (s *AccountService) GetBalance(id string) (int, error)
func (s *AccountService) Reset()
func (s *AccountService) Deposit(destination string, amount int) model.AccountInfo
func (s *AccountService) Withdraw(origin string, amount int) (model.AccountInfo, error)
func (s *AccountService) Transfer(origin, destination string, amount int) (model.AccountInfo, model.AccountInfo, error)
```

**Key decisions:**

- `GetBalance` returns error when account doesn't exist (handler maps to 404)
- `Deposit` never fails — creates account if needed, always returns success
- `Withdraw` returns error if origin doesn't exist
- `Transfer` returns error if origin doesn't exist; destination is NOT created on failure
- Errors are simple sentinel errors: `ErrAccountNotFound`

**Transfer atomicity:**

Since the store uses a mutex, transfer calls `store.Get` + `store.Upsert` + `store.Upsert` within a single service method. For true atomicity under the in-memory model, the store needs a method or the service needs direct lock access.

**Approach:** Add a `Lock()` / `Unlock()` method to the store interface, or handle transfer as a single store operation. Simpler: make the store expose a `Transfer(from, to string, amount int) error` method that does everything under one lock.

**Final decision:** Keep the store simple with Get/Upsert/Reset. Add a `WithLock(fn func())` method so the service can group operations atomically:

```go
type AccountStore interface {
    Get(id string) (balance int, exists bool)
    Upsert(id string, balance int)
    Reset()
    WithLock(fn func())
}
```

This keeps store logic minimal while allowing the service to compose atomic operations.

### Handler Layer — `handler.Handler`

```go
type Handler struct {
    service *service.AccountService
}

func NewHandler(svc *service.AccountService) *Handler

func (h *Handler) HandleReset(w http.ResponseWriter, r *http.Request)
func (h *Handler) HandleBalance(w http.ResponseWriter, r *http.Request)
func (h *Handler) HandleEvent(w http.ResponseWriter, r *http.Request)
```

**Response formatting rules:**

| Endpoint     | Success                | Failure        |
|--------------|------------------------|----------------|
| POST /reset  | `200` body `OK`        | —              |
| GET /balance | `200` body `{int}`     | `404` body `0` |
| POST /event  | `201` body `{json}`    | `404` body `0` |

- Success responses for events use `Content-Type: application/json`
- Failure responses are plain text `0`
- Balance success is plain text integer

### Model Layer — `model/model.go`

```go
// Event represents the input for POST /event
type Event struct {
    Type        string `json:"type"`
    Origin      string `json:"origin,omitempty"`
    Destination string `json:"destination,omitempty"`
    Amount      int    `json:"amount"`
}

// AccountInfo represents an account in API responses
type AccountInfo struct {
    ID      string `json:"id"`
    Balance int    `json:"balance"`
}

// Response types for each event
type DepositResponse struct {
    Destination AccountInfo `json:"destination"`
}

type WithdrawResponse struct {
    Origin AccountInfo `json:"origin"`
}

type TransferResponse struct {
    Origin      AccountInfo `json:"origin"`
    Destination AccountInfo `json:"destination"`
}
```

## Error Handling

Single sentinel error, keep it minimal:

```go
var ErrAccountNotFound = errors.New("account not found")
```

Handler maps this to `404 0`. Any other error would be a 500, but the spec doesn't require it.

## Concurrency Model

- `sync.RWMutex` in the store handles all concurrency
- Read operations (`Get`) use `RLock` — concurrent reads OK
- Write operations (`Upsert`, `Reset`) use `Lock` — exclusive access
- `WithLock` uses `Lock` for composite atomic operations (transfer)
- No goroutines, channels, or async patterns needed

## Testing Strategy

### Unit Tests — Store (`store/account_store_test.go`)

- Get on empty store → not found
- Upsert then Get → correct balance
- Upsert overwrites previous value
- Reset clears all accounts
- WithLock groups operations atomically

### Unit Tests — Service (`service/account_service_test.go`)

- Deposit creates new account
- Deposit adds to existing account
- Withdraw from non-existing → error
- Withdraw from existing → correct balance
- Transfer from non-existing → error
- Transfer success → origin debited, destination credited
- Transfer creates destination if needed
- GetBalance non-existing → error
- GetBalance existing → correct value
- Reset clears state

### Integration Tests — Handler (`handler/handler_test.go`)

Reproduce the exact EBANX test sequence:

1. POST /reset → 200
2. GET /balance?account_id=1234 → 404 "0"
3. POST /event deposit 100 +10 → 201 json
4. POST /event deposit 100 +10 → 201 json (balance 20)
5. GET /balance?account_id=100 → 200 "20"
6. POST /event withdraw 200 -10 → 404 "0"
7. POST /event withdraw 100 -5 → 201 json (balance 15)
8. POST /event transfer 100→300 15 → 201 json
9. POST /event transfer 200→300 15 → 404 "0"

## Configuration

Minimal. Single env var or flag:

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}
```

No config files, no frameworks.