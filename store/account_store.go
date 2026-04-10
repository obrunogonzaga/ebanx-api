package store

import (
	"sync"

	"github.com/brunogonzaga/ebanx-api/model"
)

type AccountStore interface {
	Get(id string) (balance int, exists bool)
	Upsert(id string, balance int)
	Reset()
	Transfer(from, to string, amount int) (fromBal, toBal int, err error)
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

func (s *MemoryStore) Transfer(from, to string, amount int) (int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fromBal, ok := s.accounts[from]
	if !ok {
		return 0, 0, model.ErrAccountNotFound
	}
	if from == to {
		return fromBal, fromBal, nil
	}
	fromBal -= amount
	toBal := s.accounts[to] + amount
	s.accounts[from] = fromBal
	s.accounts[to] = toBal
	return fromBal, toBal, nil
}
