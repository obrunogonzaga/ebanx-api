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
