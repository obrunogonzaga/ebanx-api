package store

import (
	"errors"
	"sync"
	"testing"

	"github.com/brunogonzaga/ebanx-api/model"
)

const errUnexpected = "unexpected err: %v"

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

func TestTransferSuccessDebitsAndCredits(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("100", 50)
	s.Upsert("200", 5)
	fromBal, toBal, err := s.Transfer("100", "200", 20)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if fromBal != 30 || toBal != 25 {
		t.Fatalf("expected (30,25), got (%d,%d)", fromBal, toBal)
	}
	if b, _ := s.Get("100"); b != 30 {
		t.Fatalf("origin not persisted: %d", b)
	}
	if b, _ := s.Get("200"); b != 25 {
		t.Fatalf("destination not persisted: %d", b)
	}
}

func TestTransferMissingOriginReturnsNotFound(t *testing.T) {
	s := NewMemoryStore()
	_, _, err := s.Transfer("100", "200", 10)
	if !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
	if _, ok := s.Get("200"); ok {
		t.Fatalf("destination must not be auto-created on failure")
	}
}

func TestTransferAutoCreatesDestination(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("100", 50)
	fromBal, toBal, err := s.Transfer("100", "300", 15)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if fromBal != 35 || toBal != 15 {
		t.Fatalf("expected (35,15), got (%d,%d)", fromBal, toBal)
	}
	if b, ok := s.Get("300"); !ok || b != 15 {
		t.Fatalf("destination not created: ok=%v bal=%d", ok, b)
	}
}

func TestTransferSameAccountIsNoop(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("100", 50)
	fromBal, toBal, err := s.Transfer("100", "100", 10)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if fromBal != 50 || toBal != 50 {
		t.Fatalf("expected (50,50), got (%d,%d)", fromBal, toBal)
	}
	if b, _ := s.Get("100"); b != 50 {
		t.Fatalf("balance changed: %d", b)
	}
}

func TestTransferConcurrentPreservesTotal(t *testing.T) {
	s := NewMemoryStore()
	s.Upsert("A", 1000)
	s.Upsert("B", 1000)

	const workers = 50
	const perWorker = 100
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range perWorker {
				if _, _, err := s.Transfer("A", "B", 1); err != nil {
					t.Errorf("transfer failed: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()

	a, _ := s.Get("A")
	b, _ := s.Get("B")
	if a+b != 2000 {
		t.Fatalf("total changed: A=%d B=%d", a, b)
	}
	if a != 1000-workers*perWorker {
		t.Fatalf("A expected %d, got %d", 1000-workers*perWorker, a)
	}
	if b != 1000+workers*perWorker {
		t.Fatalf("B expected %d, got %d", 1000+workers*perWorker, b)
	}
}
