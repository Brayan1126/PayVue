package income

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrIncomeNotFound    = errors.New("income not found")
	ErrInvalidIncomeData = errors.New("invalid income data")
	ErrDatabaseError     = errors.New("database error")
)

// Income representa un ingreso registrado por un usuario.
type Income struct {
	ID        int
	UserID    int
	Amount    float64
	Source    string
	Date      time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// OwnerID implementa common.Owned.
func (i *Income) OwnerID() int { return i.UserID }

// Validate aplica las reglas de negocio del ingreso.
func (i *Income) Validate() error {
	if i.Amount <= 0 || strings.TrimSpace(i.Source) == "" || i.Date.IsZero() {
		return ErrInvalidIncomeData
	}
	return nil
}

// CreateIncomeRequest son los datos para crear un ingreso.
type CreateIncomeRequest struct {
	UserID int
	Amount float64
	Source string
	Date   string
}

// UpdateIncomeRequest son los datos editables de un ingreso.
type UpdateIncomeRequest struct {
	Amount float64
	Source string
	Date   string
}

// IncomeResponse es la representación JSON de un ingreso.
type IncomeResponse struct {
	ID     int     `json:"id"`
	Amount float64 `json:"amount"`
	Source string  `json:"source"`
	Date   string  `json:"date"`
}
