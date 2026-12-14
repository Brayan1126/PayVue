// Package common reúne abstracciones compartidas por todas las entidades del dominio.
package common

import (
	"errors"
	"time"
)

// DateLayout es el formato de fecha que usa la API (AAAA-MM-DD).
const DateLayout = "2006-01-02"

// ErrInvalidDate se devuelve cuando una fecha no cumple DateLayout.
var ErrInvalidDate = errors.New("invalid date, expected YYYY-MM-DD")

// Owned lo implementa toda entidad que pertenece a un usuario (Income, Debt, Payment).
// Permite aplicar la misma regla de autorización a tipos distintos (polimorfismo).
type Owned interface {
	OwnerID() int
}

// IsOwnedBy indica si la entidad pertenece al usuario dado.
func IsOwnedBy(entity Owned, userID int) bool {
	return userID > 0 && entity.OwnerID() == userID
}

// ParseDate convierte una fecha AAAA-MM-DD en time.Time.
func ParseDate(value string) (time.Time, error) {
	t, err := time.Parse(DateLayout, value)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return t, nil
}
