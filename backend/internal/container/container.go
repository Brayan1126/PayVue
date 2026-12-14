// Package container arma el grafo de dependencias de la aplicación
// (composition root): base de datos → repositorios → servicios → handlers.
package container

import (
	"database/sql"
	"fmt"

	"github.com/payvue/payvue-backend/internal/config"
	"github.com/payvue/payvue-backend/pkg/auth"
	"github.com/payvue/payvue-backend/pkg/domain/debt"
	"github.com/payvue/payvue-backend/pkg/domain/income"
	"github.com/payvue/payvue-backend/pkg/domain/payment"
	"github.com/payvue/payvue-backend/pkg/domain/user"
	"github.com/payvue/payvue-backend/pkg/repository/database"
	debtRepo "github.com/payvue/payvue-backend/pkg/repository/debt"
	incomeRepo "github.com/payvue/payvue-backend/pkg/repository/income"
	paymentRepo "github.com/payvue/payvue-backend/pkg/repository/payment"
	userRepo "github.com/payvue/payvue-backend/pkg/repository/user"
	"github.com/payvue/payvue-backend/pkg/rest/api"
	"github.com/payvue/payvue-backend/pkg/utils/fileupload"
)

// Container guarda las dependencias construidas y la conexión a la BD.
type Container struct {
	DB      *sql.DB
	Handler *api.Handler
}

// New crea todas las dependencias a partir de la configuración.
func New(cfg config.Config) (*Container, error) {
	db, err := database.InitDB(cfg.DatabasePath)
	if err != nil {
		return nil, err
	}

	storage, err := fileupload.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initializing storage: %w", err)
	}

	debts := debtRepo.NewRepository(db)

	handler := api.NewHandler(api.Dependencies{
		Users:    user.New(userRepo.NewRepository(db)),
		Incomes:  income.New(incomeRepo.NewRepository(db)),
		Debts:    debt.New(debts),
		Payments: payment.New(paymentRepo.NewRepository(db), debts),
		Tokens:   auth.NewJWTService(cfg.JWTSecret, cfg.TokenTTL),
		Storage:  storage,
	})

	return &Container{DB: db, Handler: handler}, nil
}

// Close libera la conexión a la base de datos.
func (c *Container) Close() error {
	if c.DB != nil {
		return c.DB.Close()
	}
	return nil
}
