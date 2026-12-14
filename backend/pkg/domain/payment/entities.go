package payment

import (
	"errors"
	"time"
)

var (
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrInvalidPaymentData = errors.New("invalid payment data")
	ErrDatabaseError      = errors.New("database error")
	ErrDebtNotFound       = errors.New("debt not found")
	ErrDebtAlreadyPaid    = errors.New("debt already paid")
)

// Payment representa un abono a una deuda, con recibo opcional.
type Payment struct {
	ID              int
	UserID          int
	Amount          float64
	DebtID          int
	ReceiptFilename string
	Date            time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// OwnerID implementa common.Owned.
func (p *Payment) OwnerID() int { return p.UserID }

// Validate aplica las reglas de negocio del pago.
func (p *Payment) Validate() error {
	if p.Amount <= 0 || p.DebtID <= 0 || p.Date.IsZero() {
		return ErrInvalidPaymentData
	}
	return nil
}

// HasReceipt indica si el pago tiene un recibo adjunto.
func (p *Payment) HasReceipt() bool { return p.ReceiptFilename != "" }

// PaymentWithDebt es un pago junto con los datos de su deuda (para listados).
type PaymentWithDebt struct {
	Payment
	DebtName              string
	DebtRemainingAmount   float64
	DebtInstallmentAmount float64
}

// CreatePaymentRequest son los datos para registrar un pago.
type CreatePaymentRequest struct {
	UserID int
	Amount float64
	DebtID int
	Date   string
}

// PaymentResponse es la representación JSON de un pago.
type PaymentResponse struct {
	ID                    int     `json:"id"`
	DebtID                int     `json:"debt_id"`
	Amount                float64 `json:"amount"`
	Date                  string  `json:"date"`
	CreatedAt             string  `json:"created_at"`
	DebtName              string  `json:"debt_name"`
	RemainingInstallments int     `json:"remaining_installments"`
	RemainingAmount       float64 `json:"remaining_amount"`
	ReceiptURL            string  `json:"receipt_url"`
}
