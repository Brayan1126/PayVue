package user

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrDatabaseError      = errors.New("database error")
	ErrHashingPassword    = errors.New("error hashing password")
	ErrWeakPassword       = errors.New("password must have at least 6 characters")
)

// MinPasswordLength es la longitud mínima de contraseña.
const MinPasswordLength = 6

// User es una cuenta de PayVue. La contraseña nunca se guarda en claro.
type User struct {
	ID           int
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RegisterRequest son los datos para crear una cuenta.
type RegisterRequest struct {
	Email    string
	Password string
}

// LoginRequest son las credenciales para iniciar sesión.
type LoginRequest struct {
	Email    string
	Password string
}

// NormalizeEmail deja el email en minúsculas y sin espacios, para que
// "Ana@Mail.com" y "ana@mail.com" sean la misma cuenta.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
