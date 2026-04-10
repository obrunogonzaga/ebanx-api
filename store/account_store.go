package store

import "sync"

type AccountStore interface {
	Get(id string) (balance int, exists bool)
	Upsert(id string, balance int)
	Reset()
	WithLock(fn func())
}

type MemoryStore struct {
	mu       sync.RWMutex
	accounts map[string]int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{accounts: make(map[string]int)}
}

func (s *MemoryStore) Get(id string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bal, ok := s.accounts[id]
	return bal, ok
}

func (s *MemoryStore) Upsert(id string, balance int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accounts[id] = balance
}

func (s *MemoryStore) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accounts = make(map[string]int)
}

// WithLock runs fn under exclusive lock. fn must not call Get/Upsert/Reset
// on this store (sync.RWMutex is not reentrant).
func (s *MemoryStore) WithLock(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn()
}
