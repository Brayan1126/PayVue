package debt

import (
	"errors"
	"math"
	"strings"
	"time"
)

var (
	ErrDebtNotFound    = errors.New("debt not found")
	ErrInvalidDebtData = errors.New("invalid debt data")
	ErrDatabaseError   = errors.New("database error")
)

// Debt representa una obligación crediticia del usuario.
type Debt struct {
	ID                int
	UserID            int
	Name              string
	TotalAmount       float64
	RemainingAmount   float64
	DueDate           time.Time
	InterestRate      float64
	NumInstallments   int
	InstallmentAmount float64
	PaymentDay        int
	Paid              bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// OwnerID implementa common.Owned.
func (d *Debt) OwnerID() int { return d.UserID }

// Validate aplica las reglas de negocio de la deuda.
func (d *Debt) Validate() error {
	switch {
	case strings.TrimSpace(d.Name) == "",
		d.TotalAmount <= 0,
		d.RemainingAmount < 0,
		d.RemainingAmount > d.TotalAmount,
		d.InterestRate < 0,
		d.NumInstallments <= 0,
		d.InstallmentAmount <= 0,
		d.PaymentDay < 1 || d.PaymentDay > 31,
		d.DueDate.IsZero():
		return ErrInvalidDebtData
	}
	return nil
}

// RemainingPayments calcula cuántas cuotas completas faltan por pagar.
func (d *Debt) RemainingPayments() int {
	if d.InstallmentAmount <= 0 {
		return 0
	}
	return int(math.Ceil(d.RemainingAmount / d.InstallmentAmount))
}

// CreateDebtRequest son los datos para crear una deuda.
type CreateDebtRequest struct {
	UserID            int
	Name              string
	TotalAmount       float64
	RemainingAmount   float64
	DueDate           string
	InterestRate      float64
	NumInstallments   int
	InstallmentAmount float64
	PaymentDay        int
}

// UpdateDebtRequest son los datos editables de una deuda.
type UpdateDebtRequest struct {
	Name              string
	TotalAmount       float64
	RemainingAmount   float64
	DueDate           string
	InterestRate      float64
	NumInstallments   int
	InstallmentAmount float64
	PaymentDay        int
	Paid              bool
}

// DebtResponse es la representación JSON de una deuda.
type DebtResponse struct {
	ID                int     `json:"id"`
	Name              string  `json:"name"`
	TotalAmount       float64 `json:"total_amount"`
	RemainingAmount   float64 `json:"remaining_amount"`
	DueDate           string  `json:"due_date"`
	InterestRate      float64 `json:"interest_rate"`
	NumInstallments   int     `json:"num_installments"`
	InstallmentAmount float64 `json:"installment_amount"`
	PaymentDay        int     `json:"payment_day"`
	RemainingPayments int     `json:"remaining_payments"`
	Paid              bool    `json:"paid"`
}
