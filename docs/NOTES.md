# Engineering Notes

Running list of design concerns / follow-ups surfaced during implementation.
Addressed before or during the referenced task.

---

## [Task 4] Revisit `WithLock` — dead-end for atomic Transfer

**Surfaced during:** Task 3 code review.

### Problem

`store.MemoryStore.WithLock(fn func())` acquires the exclusive `sync.RWMutex`
and runs `fn`. But `fn` cannot call `Get` / `Upsert` / `Reset` on the same
store — `sync.RWMutex` is not reentrant, so a nested lock attempt deadlocks.

That makes it impossible to implement atomic Transfer the obvious way:

```go
// service.Transfer — DEADLOCKS:
s.store.WithLock(func() {
    bal, ok := s.store.Get(origin)        // tries to RLock while Lock held
    if !ok { return }
    s.store.Upsert(origin, bal-amount)    // tries to Lock while Lock held
    dst, _ := s.store.Get(destination)
    s.store.Upsert(destination, dst+amount)
})
```

### Why it slipped through

SPECS.md lists `WithLock` as the chosen primitive after rejecting a direct
`Transfer(from, to, amount)` method on the store. The trade-off was noted but
the reentrancy issue was not. Task 3 ships the primitive as specified; Task 4
is where it breaks.

### Options for Task 4

1. **Push Transfer into the store** (recommended)
   Replace `WithLock` with `Transfer(from, to string, amount int) (fromBal, toBal int, err error)`
   on the `AccountStore` interface. Everything happens under one lock inside
   the store; service layer just calls it. Keeps locking concerns in one place.
   Downside: a pinch of business logic (the error on missing origin) leaks
   into the store. Acceptable — it's a primitive operation, not policy.

2. **Expose unexported lock-free helpers**
   Keep `WithLock`, add `getUnsafe` / `upsertUnsafe` for use inside `fn`.
   Both must be in `package store` so callers can't reach them — forces the
   service to live in the same package, which defeats the layering.

3. **Swap `sync.RWMutex` for a reentrant mutex**
   No stdlib reentrant mutex. Would need a third-party dep or hand-rolled
   goroutine-id tracking. Adds complexity for no real win. Reject.

### Decision

Go with **Option 1** when starting Task 4:

- Add `Transfer(from, to string, amount int) (fromBal, toBal int, err error)`
  to `AccountStore` interface.
- Implement on `MemoryStore` under a single `Lock`.
- Return `model.ErrAccountNotFound` when `from` doesn't exist; do NOT create
  destination in that case (PRD rule).
- Remove `WithLock` from the interface and impl — it has no caller.
- Update SPECS.md Store Layer section to reflect the change.
- Update Task 3 tests: drop `TestWithLock_executesFunction`, add tests for
  `Transfer` on the store (success, missing origin, auto-create destination).

Task 4 then implements `service.Transfer` as a thin wrapper that calls
`store.Transfer` and maps the result into `model.AccountInfo` pairs.

### Secondary note — weak `WithLock` test

`TestWithLock_executesFunction` only asserts the fn ran, not that it ran
under the lock. Moot once `WithLock` is removed per Option 1. If we keep
`WithLock` for any reason, strengthen the test with a concurrent writer
that must block until the fn finishes.

---

## [Task 5] Deposit/Withdraw read-modify-write is not atomic

**Surfaced during:** Task 4 code review.

### Problem

`service.Deposit` and `service.Withdraw` do `store.Get` → compute →
`store.Upsert` across two separate lock cycles. Two concurrent
`Deposit("100", 10)` calls can both read `bal=0` and both write `10`,
losing one deposit. Same race for `Withdraw`.

`Transfer` was already pushed into the store to avoid exactly this, so
leaving `Deposit`/`Withdraw` split is inconsistent. PRD doesn't demand
concurrency at scale, but SPECS §Concurrency Model claims "basic
thread-safety" — which this violates.

### Fix (for Task 5 or a dedicated refactor commit)

Add a single primitive to `AccountStore`:

```go
Add(id string, delta int) (balance int, existed bool)
```

Implementation: one `mu.Lock()`, `accounts[id] += delta`, return new
balance and whether the key existed before. Service layer:

- `Deposit(dest, amt)` → `bal, _ := store.Add(dest, +amt)` → info.
- `Withdraw(origin, amt)` → `bal, existed := store.Add(origin, -amt)`;
  if `!existed`, revert with `store.Add(origin, +amt)` and return
  `ErrAccountNotFound`. Or better: add a `Withdraw(id, amount)` store
  method that checks existence and subtracts under one lock (symmetric
  to `Transfer`).

**Recommendation:** symmetry with `Transfer` wins — add `Deposit` and
`Withdraw` to the store interface as atomic primitives, keep the
service as a thin mapping layer. Small store, simple service.

### Why deferred

Task 4 scope is "add service with business logic", not "rewrite store
primitives". Fixing this now would snowball the commit. Task 5 (HTTP
handlers) will expose these service methods via HTTP, so the handler
tests will be the first thing that could exercise concurrency — fix
here before handler lands.
