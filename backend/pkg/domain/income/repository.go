package income

import "context"

// Repository define el acceso a datos que necesita el servicio de ingresos.
// La implementación concreta (SQLite) vive en pkg/repository/income.
type Repository interface {
	CreateIncome(ctx context.Context, income *Income) (*Income, error)
	GetIncomesByUserID(ctx context.Context, userID int) ([]Income, error)
	GetIncomeByID(ctx context.Context, id int) (*Income, error)
	UpdateIncome(ctx context.Context, income *Income) (*Income, error)
	DeleteIncome(ctx context.Context, id int) error
}
