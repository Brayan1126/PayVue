package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/payvue/payvue-backend/pkg/domain/payment"
	"github.com/payvue/payvue-backend/pkg/utils/fileupload"
)

func (h *Handler) listPayments(w http.ResponseWriter, r *http.Request) {
	payments, err := h.deps.Payments.GetPaymentsByUserID(r.Context(), currentUserID(r))
	if err != nil {
		respondPaymentError(w, err)
		return
	}
	out := make([]payment.PaymentResponse, len(payments))
	for i, p := range payments {
		out[i] = payment.ToPaymentResponse(p)
	}
	respondJSON(w, http.StatusOK, out)
}

// createPayment recibe multipart/form-data: amount, debt_id, date (opcional)
// y receipt (archivo opcional).
func (h *Handler) createPayment(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, fileupload.MaxFileSize+1<<20)
	if err := r.ParseMultipartForm(fileupload.MaxFileSize); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_form", "Formulario inválido o archivo mayor a 10 MB")
		return
	}

	amount, errAmount := strconv.ParseFloat(r.FormValue("amount"), 64)
	debtID, errDebt := strconv.Atoi(r.FormValue("debt_id"))
	if errAmount != nil || errDebt != nil {
		respondError(w, http.StatusBadRequest, "invalid_payment", "amount y debt_id son obligatorios y numéricos")
		return
	}

	request := payment.CreatePaymentRequest{
		UserID: currentUserID(r),
		Amount: amount,
		DebtID: debtID,
		Date:   r.FormValue("date"),
	}

	var filename string
	file, header, err := r.FormFile("receipt")
	if err == nil {
		defer file.Close()
		filename, err = h.deps.Storage.Save(file, header)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_receipt", err.Error())
			return
		}
	}

	p, err := h.deps.Payments.CreatePayment(r.Context(), request, filename)
	if err != nil {
		// El pago no se registró: no se deja el recibo huérfano en disco.
		_ = h.deps.Storage.Delete(filename)
		respondPaymentError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Pago registrado exitosamente",
		"id":      p.ID,
		"debt_id": p.DebtID,
		"amount":  p.Amount,
	})
}

func (h *Handler) deletePayment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.deps.Payments.DeletePayment(r.Context(), currentUserID(r), id); err != nil {
		respondPaymentError(w, err)
		return
	}
	respondMessage(w, http.StatusOK, "Pago eliminado exitosamente")
}

// getReceipt sirve el archivo solo si pertenece a un pago del usuario.
func (h *Handler) getReceipt(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	path := h.deps.Storage.Path(filename)
	if path == "" || !h.deps.Payments.CanAccessReceipt(r.Context(), currentUserID(r), filename) {
		respondError(w, http.StatusNotFound, "receipt_not_found", "Recibo no encontrado")
		return
	}
	http.ServeFile(w, r, path)
}

func respondPaymentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, payment.ErrPaymentNotFound):
		respondError(w, http.StatusNotFound, "payment_not_found", "Pago no encontrado")
	case errors.Is(err, payment.ErrDebtNotFound):
		respondError(w, http.StatusNotFound, "debt_not_found", "La deuda no existe")
	case errors.Is(err, payment.ErrDebtAlreadyPaid):
		respondError(w, http.StatusConflict, "debt_already_paid", "La deuda ya está saldada")
	case errors.Is(err, payment.ErrInvalidPaymentData):
		respondError(w, http.StatusBadRequest, "invalid_payment", "Datos de pago inválidos (monto > 0, deuda y fecha AAAA-MM-DD)")
	default:
		respondError(w, http.StatusInternalServerError, "payment_error", "Error al procesar el pago")
	}
}
