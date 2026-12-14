package user

import (
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Service define los casos de uso de cuentas de usuario.
type Service interface {
	Register(ctx context.Context, request RegisterRequest) (*User, error)
	Login(ctx context.Context, request LoginRequest) (*User, error)
	ChangePassword(ctx context.Context, userID int, currentPassword, newPassword string) error
}

type service struct {
	repo Repository
	now  func() time.Time
}

// New crea el servicio de usuarios con su repositorio (inyección de dependencias).
func New(repo Repository) Service {
	return &service{repo: repo, now: time.Now}
}

func (s *service) Register(ctx context.Context, request RegisterRequest) (*User, error) {
	email := NormalizeEmail(request.Email)
	if len(request.Password) < MinPasswordLength {
		return nil, ErrWeakPassword
	}

	existing, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, ErrHashingPassword
	}

	now := s.now()
	return s.repo.CreateUser(ctx, &User{
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    now,
		UpdatedAt:    now,
	})
}

// Login devuelve el usuario si las credenciales son correctas. Ante email
// inexistente o contraseña errónea responde el mismo error, para no revelar
// qué cuentas existen.
func (s *service) Login(ctx context.Context, request LoginRequest) (*User, error) {
	u, err := s.repo.GetUserByEmail(ctx, NormalizeEmail(request.Email))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(request.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	return u, nil
}

// ChangePassword exige la contraseña actual antes de guardar la nueva.
func (s *service) ChangePassword(ctx context.Context, userID int, currentPassword, newPassword string) error {
	if len(newPassword) < MinPasswordLength {
		return ErrWeakPassword
	}

	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return ErrHashingPassword
	}
	return s.repo.UpdatePassword(ctx, userID, string(hash), s.now())
}
