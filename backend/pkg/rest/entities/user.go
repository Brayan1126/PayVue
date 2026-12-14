package entities

import "github.com/payvue/payvue-backend/pkg/domain/user"

// RegisterRequest es el cuerpo de POST /auth/register.
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// LoginRequest es el cuerpo de POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// ChangePasswordRequest es el cuerpo de POST /auth/change-password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}

// AuthResponse es la respuesta de registro y login. Token solo viene en el login.
type AuthResponse struct {
	Message string `json:"message"`
	UserID  int    `json:"user_id"`
	Email   string `json:"email"`
	Token   string `json:"token,omitempty"`
}

func (r RegisterRequest) ToDomain() user.RegisterRequest {
	return user.RegisterRequest{Email: r.Email, Password: r.Password}
}

func (r LoginRequest) ToDomain() user.LoginRequest {
	return user.LoginRequest{Email: r.Email, Password: r.Password}
}
