package api

import (
	"errors"
	"net/http"

	"github.com/payvue/payvue-backend/pkg/domain/debt"
	"github.com/payvue/payvue-backend/pkg/rest/entities"
)

func (h *Handler) listDebts(w http.ResponseWriter, r *http.Request) {
	debts, err := h.deps.Debts.GetDebtsByUserID(r.Context(), currentUserID(r))
	if err != nil {
		respondDebtError(w, err)
		return
	}
	out := make([]debt.DebtResponse, len(debts))
	for i := range debts {
		out[i] = debt.ToDebtResponse(&debts[i])
	}
	respondJSON(w, http.StatusOK, out)
}

func (h *Handler) getDebt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	d, err := h.deps.Debts.GetDebt(r.Context(), currentUserID(r), id)
	if err != nil {
		respondDebtError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, debt.ToDebtResponse(d))
}

func (h *Handler) createDebt(w http.ResponseWriter, r *http.Request) {
	var req entities.CreateDebtRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	domainReq := req.ToDomain()
	domainReq.UserID = currentUserID(r)

	d, err := h.deps.Debts.CreateDebt(r.Context(), domainReq)
	if err != nil {
		respondDebtError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, debt.ToDebtResponse(d))
}

func (h *Handler) updateDebt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req entities.UpdateDebtRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	d, err := h.deps.Debts.UpdateDebt(r.Context(), currentUserID(r), id, req.ToDomain())
	if err != nil {
		respondDebtError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, debt.ToDebtResponse(d))
}

func (h *Handler) deleteDebt(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.deps.Debts.DeleteDebt(r.Context(), currentUserID(r), id); err != nil {
		respondDebtError(w, err)
		return
	}
	respondMessage(w, http.StatusOK, "Deuda eliminada exitosamente")
}

func respondDebtError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, debt.ErrDebtNotFound):
		respondError(w, http.StatusNotFound, "debt_not_found", "Deuda no encontrada")
	case errors.Is(err, debt.ErrInvalidDebtData):
		respondError(w, http.StatusBadRequest, "invalid_debt", "Datos de deuda inválidos (revisa montos, cuotas, día de pago y fecha AAAA-MM-DD)")
	default:
		respondError(w, http.StatusInternalServerError, "debt_error", "Error al procesar la deuda")
	}
}
