package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brunogonzaga/ebanx-api/model"
	"github.com/brunogonzaga/ebanx-api/service"
	"github.com/brunogonzaga/ebanx-api/store"
)

func newHandler() *Handler {
	return NewHandler(service.NewAccountService(store.NewMemoryStore()))
}

func postEvent(h *Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/event", strings.NewReader(body))
	h.HandleEvent(rec, req)
	return rec
}

func getBalance(h *Handler, id string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/balance?account_id="+id, nil)
	h.HandleBalance(rec, req)
	return rec
}

func TestResetReturnsOK(t *testing.T) {
	h := newHandler()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reset", nil)
	h.HandleReset(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "OK" {
		t.Fatalf("expected OK, got %q", rec.Body.String())
	}
}

func TestBalanceNonExistingReturns404(t *testing.T) {
	h := newHandler()
	rec := getBalance(h, "1234")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if rec.Body.String() != "0" {
		t.Fatalf("expected 0, got %q", rec.Body.String())
	}
}

func TestDepositNewAccount(t *testing.T) {
	h := newHandler()
	rec := postEvent(h, `{"type":"deposit","destination":"100","amount":10}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var resp model.DepositResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Destination.ID != "100" || resp.Destination.Balance != 10 {
		t.Fatalf("got %+v", resp)
	}
}

func TestDepositExistingAccumulates(t *testing.T) {
	h := newHandler()
	postEvent(h, `{"type":"deposit","destination":"100","amount":10}`)
	rec := postEvent(h, `{"type":"deposit","destination":"100","amount":10}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var resp model.DepositResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Destination.Balance != 20 {
		t.Fatalf("expected balance 20, got %d", resp.Destination.Balance)
	}
}

func TestBalanceExistingReturns200(t *testing.T) {
	h := newHandler()
	postEvent(h, `{"type":"deposit","destination":"100","amount":20}`)
	rec := getBalance(h, "100")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "20" {
		t.Fatalf("expected 20, got %q", rec.Body.String())
	}
}

func TestWithdrawNonExistingReturns404(t *testing.T) {
	h := newHandler()
	rec := postEvent(h, `{"type":"withdraw","origin":"200","amount":10}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if rec.Body.String() != "0" {
		t.Fatalf("expected 0, got %q", rec.Body.String())
	}
}

func TestWithdrawExistingReturns201(t *testing.T) {
	h := newHandler()
	postEvent(h, `{"type":"deposit","destination":"100","amount":20}`)
	rec := postEvent(h, `{"type":"withdraw","origin":"100","amount":5}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var resp model.WithdrawResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Origin.ID != "100" || resp.Origin.Balance != 15 {
		t.Fatalf("got %+v", resp)
	}
}

func TestTransferSuccessReturns201(t *testing.T) {
	h := newHandler()
	postEvent(h, `{"type":"deposit","destination":"100","amount":50}`)
	rec := postEvent(h, `{"type":"transfer","origin":"100","destination":"300","amount":15}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var resp model.TransferResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Origin.ID != "100" || resp.Origin.Balance != 35 {
		t.Fatalf("origin: got %+v", resp.Origin)
	}
	if resp.Destination.ID != "300" || resp.Destination.Balance != 15 {
		t.Fatalf("destination: got %+v", resp.Destination)
	}
}

func TestTransferNonExistingOriginReturns404(t *testing.T) {
	h := newHandler()
	rec := postEvent(h, `{"type":"transfer","origin":"200","destination":"300","amount":15}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if rec.Body.String() != "0" {
		t.Fatalf("expected 0, got %q", rec.Body.String())
	}
}

func TestFullEBANXSequence(t *testing.T) {
	h := newHandler()

	// 1. Reset
	rec := httptest.NewRecorder()
	h.HandleReset(rec, httptest.NewRequest(http.MethodPost, "/reset", nil))
	if rec.Code != 200 || rec.Body.String() != "OK" {
		t.Fatalf("reset: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// 2. Balance non-existing
	rec = getBalance(h, "1234")
	if rec.Code != 404 || rec.Body.String() != "0" {
		t.Fatalf("balance 1234: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// 3. Deposit 100 +10
	rec = postEvent(h, `{"type":"deposit","destination":"100","amount":10}`)
	if rec.Code != 201 {
		t.Fatalf("deposit: code=%d", rec.Code)
	}
	var dep model.DepositResponse
	json.NewDecoder(rec.Body).Decode(&dep)
	if dep.Destination.ID != "100" || dep.Destination.Balance != 10 {
		t.Fatalf("deposit: %+v", dep)
	}

	// 4. Deposit 100 +10 again
	rec = postEvent(h, `{"type":"deposit","destination":"100","amount":10}`)
	if rec.Code != 201 {
		t.Fatalf("deposit2: code=%d", rec.Code)
	}
	json.NewDecoder(rec.Body).Decode(&dep)
	if dep.Destination.Balance != 20 {
		t.Fatalf("deposit2: balance=%d", dep.Destination.Balance)
	}

	// 5. Balance 100 → 20
	rec = getBalance(h, "100")
	if rec.Code != 200 || rec.Body.String() != "20" {
		t.Fatalf("balance 100: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// 6. Withdraw non-existing 200
	rec = postEvent(h, `{"type":"withdraw","origin":"200","amount":10}`)
	if rec.Code != 404 || rec.Body.String() != "0" {
		t.Fatalf("withdraw 200: code=%d body=%q", rec.Code, rec.Body.String())
	}

	// 7. Withdraw 100 -5
	rec = postEvent(h, `{"type":"withdraw","origin":"100","amount":5}`)
	if rec.Code != 201 {
		t.Fatalf("withdraw 100: code=%d", rec.Code)
	}
	var wd model.WithdrawResponse
	json.NewDecoder(rec.Body).Decode(&wd)
	if wd.Origin.ID != "100" || wd.Origin.Balance != 15 {
		t.Fatalf("withdraw 100: %+v", wd)
	}

	// 8. Transfer 100→300 15
	rec = postEvent(h, `{"type":"transfer","origin":"100","destination":"300","amount":15}`)
	if rec.Code != 201 {
		t.Fatalf("transfer: code=%d", rec.Code)
	}
	var tr model.TransferResponse
	json.NewDecoder(rec.Body).Decode(&tr)
	if tr.Origin.ID != "100" || tr.Origin.Balance != 0 {
		t.Fatalf("transfer origin: %+v", tr.Origin)
	}
	if tr.Destination.ID != "300" || tr.Destination.Balance != 15 {
		t.Fatalf("transfer dest: %+v", tr.Destination)
	}

	// 9. Transfer non-existing origin 200→300
	rec = postEvent(h, `{"type":"transfer","origin":"200","destination":"300","amount":15}`)
	if rec.Code != 404 || rec.Body.String() != "0" {
		t.Fatalf("transfer 200: code=%d body=%q", rec.Code, rec.Body.String())
	}
}
