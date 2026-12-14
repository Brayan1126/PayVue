package debt

import "context"

// Repository define el acceso a datos que necesita el servicio de deudas.
// La implementación concreta (SQLite) vive en pkg/repository/debt.
type Repository interface {
	CreateDebt(ctx context.Context, debt *Debt) (*Debt, error)
	GetDebtsByUserID(ctx context.Context, userID int) ([]Debt, error)
	GetDebtByID(ctx context.Context, id int) (*Debt, error)
	UpdateDebt(ctx context.Context, debt *Debt) (*Debt, error)
	DeleteDebt(ctx context.Context, id int) error
}
