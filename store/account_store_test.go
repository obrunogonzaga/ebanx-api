package store

import "testing"

func TestGetEmptyStoreReturnsNotFound(t *testing.T) {
	s := NewMemoryStore()
	bal, ok := s.Get("100")
	if ok {
		t.Fatalf("expected exists=false, got true")
	}
	if bal != 0 {
		t.Fatalf("expected balance=0, got %d", bal)
	}
}

func TestUpsertThenGetReturnsBalance(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("100", 50)
	bal, ok := s.Get("100")
	if !ok {
		t.Fatalf("expected exists=true")
	}
	if bal != 50 {
		t.Fatalf("expected 50, got %d", bal)
	}
}

func TestUpsertOverwritesPreviousValue(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("100", 10)
	s.Upsert("100", 30)
	bal, _ := s.Get("100")
	if bal != 30 {
		t.Fatalf("expected 30, got %d", bal)
	}
}

func TestResetClearsAllAccounts(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("100", 10)
	s.Upsert("200", 20)
	s.Reset()
	if _, ok := s.Get("100"); ok {
		t.Fatalf("expected 100 gone after reset")
	}
	if _, ok := s.Get("200"); ok {
		t.Fatalf("expected 200 gone after reset")
	}
}

func TestWithLockExecutesFunction(t *testing.T) {
	s := NewMemoryStore()
	ran := false
	s.WithLock(func() {
		ran = true
	})
	if !ran {
		t.Fatalf("expected fn to run")
	}
}
