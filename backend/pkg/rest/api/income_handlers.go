package api

import (
	"errors"
	"net/http"

	"github.com/payvue/payvue-backend/pkg/domain/income"
	"github.com/payvue/payvue-backend/pkg/rest/entities"
)

func (h *Handler) listIncomes(w http.ResponseWriter, r *http.Request) {
	incomes, err := h.deps.Incomes.GetIncomesByUserID(r.Context(), currentUserID(r))
	if err != nil {
		respondIncomeError(w, err)
		return
	}
	out := make([]income.IncomeResponse, len(incomes))
	for i := range incomes {
		out[i] = income.ToIncomeResponse(&incomes[i])
	}
	respondJSON(w, http.StatusOK, out)
}

func (h *Handler) getIncome(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	inc, err := h.deps.Incomes.GetIncome(r.Context(), currentUserID(r), id)
	if err != nil {
		respondIncomeError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, income.ToIncomeResponse(inc))
}

func (h *Handler) createIncome(w http.ResponseWriter, r *http.Request) {
	var req entities.CreateIncomeRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	domainReq := req.ToDomain()
	domainReq.UserID = currentUserID(r)

	inc, err := h.deps.Incomes.CreateIncome(r.Context(), domainReq)
	if err != nil {
		respondIncomeError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, income.ToIncomeResponse(inc))
}

func (h *Handler) updateIncome(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req entities.UpdateIncomeRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	inc, err := h.deps.Incomes.UpdateIncome(r.Context(), currentUserID(r), id, req.ToDomain())
	if err != nil {
		respondIncomeError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, income.ToIncomeResponse(inc))
}

func (h *Handler) deleteIncome(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.deps.Incomes.DeleteIncome(r.Context(), currentUserID(r), id); err != nil {
		respondIncomeError(w, err)
		return
	}
	respondMessage(w, http.StatusOK, "Ingreso eliminado exitosamente")
}

func respondIncomeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, income.ErrIncomeNotFound):
		respondError(w, http.StatusNotFound, "income_not_found", "Ingreso no encontrado")
	case errors.Is(err, income.ErrInvalidIncomeData):
		respondError(w, http.StatusBadRequest, "invalid_income", "Datos de ingreso inválidos (monto > 0, fuente y fecha AAAA-MM-DD)")
	default:
		respondError(w, http.StatusInternalServerError, "income_error", "Error al procesar el ingreso")
	}
}
