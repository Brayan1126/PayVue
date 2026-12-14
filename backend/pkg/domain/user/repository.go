package user

import (
	"context"
	"time"
)

// Repository define el acceso a datos que necesita el servicio de usuarios.
// La implementación concreta (SQLite) vive en pkg/repository/user.
type Repository interface {
	CreateUser(ctx context.Context, user *User) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id int) (*User, error)
	UpdatePassword(ctx context.Context, id int, passwordHash string, updatedAt time.Time) error
}
