package service

import (
	"github.com/brunogonzaga/ebanx-api/model"
	"github.com/brunogonzaga/ebanx-api/store"
)

type AccountService struct {
	store store.AccountStore
}

func NewAccountService(s store.AccountStore) *AccountService {
	return &AccountService{store: s}
}

func (s *AccountService) Reset() {
	s.store.Reset()
}

func (s *AccountService) GetBalance(id string) (int, error) {
	bal, ok := s.store.Get(id)
	if !ok {
		return 0, model.ErrAccountNotFound
	}
	return bal, nil
}

func (s *AccountService) Deposit(destination string, amount int) model.AccountInfo {
	bal, _ := s.store.Get(destination)
	newBal := bal + amount
	s.store.Upsert(destination, newBal)
	return model.AccountInfo{ID: destination, Balance: newBal}
}

func (s *AccountService) Withdraw(origin string, amount int) (model.AccountInfo, error) {
	bal, ok := s.store.Get(origin)
	if !ok {
		return model.AccountInfo{}, model.ErrAccountNotFound
	}
	newBal := bal - amount
	s.store.Upsert(origin, newBal)
	return model.AccountInfo{ID: origin, Balance: newBal}, nil
}

func (s *AccountService) Transfer(origin, destination string, amount int) (model.AccountInfo, model.AccountInfo, error) {
	fromBal, toBal, err := s.store.Transfer(origin, destination, amount)
	if err != nil {
		return model.AccountInfo{}, model.AccountInfo{}, err
	}
	return model.AccountInfo{ID: origin, Balance: fromBal},
		model.AccountInfo{ID: destination, Balance: toBal},
		nil
}
