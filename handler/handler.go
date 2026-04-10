package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/brunogonzaga/ebanx-api/model"
	"github.com/brunogonzaga/ebanx-api/service"
)

type Handler struct {
	service *service.AccountService
}

func NewHandler(svc *service.AccountService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) HandleReset(w http.ResponseWriter, r *http.Request) {
	h.service.Reset()
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func (h *Handler) HandleBalance(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("account_id")
	bal, err := h.service.GetBalance(id)
	if errors.Is(err, model.ErrAccountNotFound) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "0")
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, bal)
}

func (h *Handler) HandleEvent(w http.ResponseWriter, r *http.Request) {
	var event model.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "deposit":
		info := h.service.Deposit(event.Destination, event.Amount)
		respondJSON(w, http.StatusCreated, model.DepositResponse{Destination: info})

	case "withdraw":
		info, err := h.service.Withdraw(event.Origin, event.Amount)
		if errors.Is(err, model.ErrAccountNotFound) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, "0")
			return
		}
		respondJSON(w, http.StatusCreated, model.WithdrawResponse{Origin: info})

	case "transfer":
		from, to, err := h.service.Transfer(event.Origin, event.Destination, event.Amount)
		if errors.Is(err, model.ErrAccountNotFound) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, "0")
			return
		}
		respondJSON(w, http.StatusCreated, model.TransferResponse{Origin: from, Destination: to})
	}
}

func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
