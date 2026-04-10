package model

import "errors"

var ErrAccountNotFound = errors.New("account not found")

type Event struct {
	Type        string `json:"type"`
	Origin      string `json:"origin,omitempty"`
	Destination string `json:"destination,omitempty"`
	Amount      int    `json:"amount"`
}

type AccountInfo struct {
	ID      string `json:"id"`
	Balance int    `json:"balance"`
}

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
