package payment

import (
	"context"

	"github.com/payvue/payvue-backend/pkg/domain/debt"
)

// Repository define el acceso a datos que necesita el servicio de pagos.
// La implementación concreta (SQLite) vive en pkg/repository/payment.
type Repository interface {
	// CreatePayment guarda el pago y descuenta su monto de la deuda en una
	// misma transacción.
	CreatePayment(ctx context.Context, payment *Payment) (*Payment, error)
	GetPaymentsByUserID(ctx context.Context, userID int) ([]PaymentWithDebt, error)
	GetPaymentByID(ctx context.Context, id int) (*Payment, error)
	// DeletePayment borra el pago y devuelve su monto a la deuda en una
	// misma transacción.
	DeletePayment(ctx context.Context, payment *Payment) error
	GetPaymentByReceipt(ctx context.Context, filename string) (*Payment, error)
}

// DebtFinder es la parte del repositorio de deudas que usa el servicio de
// pagos para verificar la deuda antes de registrar un abono.
type DebtFinder interface {
	GetDebtByID(ctx context.Context, id int) (*debt.Debt, error)
}
