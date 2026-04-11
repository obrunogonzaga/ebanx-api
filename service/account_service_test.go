package service

import (
	"errors"
	"testing"

	"github.com/brunogonzaga/ebanx-api/model"
	"github.com/brunogonzaga/ebanx-api/store"
)

const (
	errUnexpected       = "unexpected err: %v"
	errExpectedNotFound = "expected ErrAccountNotFound, got %v"
)

func newService() *AccountService {
	return NewAccountService(store.NewMemoryStore())
}

func TestDepositNewAccountCreatesWithBalance(t *testing.T) {
	s := newService()
	acc := s.Deposit("100", 10)
	if acc.ID != "100" || acc.Balance != 10 {
		t.Fatalf("got %+v", acc)
	}
}

func TestDepositExistingAccountAdds(t *testing.T) {
	s := newService()
	s.Deposit("100", 10)
	acc := s.Deposit("100", 15)
	if acc.Balance != 25 {
		t.Fatalf("expected 25, got %d", acc.Balance)
	}
}

func TestWithdrawMissingAccountReturnsNotFound(t *testing.T) {
	s := newService()
	_, err := s.Withdraw("100", 5)
	if !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf(errExpectedNotFound, err)
	}
}

func TestWithdrawExistingSubtracts(t *testing.T) {
	s := newService()
	s.Deposit("100", 20)
	acc, err := s.Withdraw("100", 5)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if acc.Balance != 15 {
		t.Fatalf("expected 15, got %d", acc.Balance)
	}
}

func TestTransferMissingOriginReturnsNotFound(t *testing.T) {
	s := newService()
	_, _, err := s.Transfer("100", "200", 10)
	if !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf(errExpectedNotFound, err)
	}
	if _, err := s.GetBalance("200"); !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf("destination must not be created on failure")
	}
}

func TestTransferSuccessDebitsAndCredits(t *testing.T) {
	s := newService()
	s.Deposit("100", 50)
	s.Deposit("200", 5)
	from, to, err := s.Transfer("100", "200", 20)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if from.ID != "100" || from.Balance != 30 {
		t.Fatalf("origin wrong: %+v", from)
	}
	if to.ID != "200" || to.Balance != 25 {
		t.Fatalf("destination wrong: %+v", to)
	}
}

func TestTransferAutoCreatesDestination(t *testing.T) {
	s := newService()
	s.Deposit("100", 50)
	_, to, err := s.Transfer("100", "300", 15)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if to.ID != "300" || to.Balance != 15 {
		t.Fatalf("got %+v", to)
	}
}

func TestGetBalanceExistingReturnsValue(t *testing.T) {
	s := newService()
	s.Deposit("100", 42)
	bal, err := s.GetBalance("100")
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}
	if bal != 42 {
		t.Fatalf("expected 42, got %d", bal)
	}
}

func TestGetBalanceMissingReturnsNotFound(t *testing.T) {
	s := newService()
	_, err := s.GetBalance("100")
	if !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf(errExpectedNotFound, err)
	}
}

func TestResetClearsAllAccounts(t *testing.T) {
	s := newService()
	s.Deposit("100", 10)
	s.Deposit("200", 20)
	s.Reset()
	if _, err := s.GetBalance("100"); !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf("100 should be gone")
	}
	if _, err := s.GetBalance("200"); !errors.Is(err, model.ErrAccountNotFound) {
		t.Fatalf("200 should be gone")
	}
}
