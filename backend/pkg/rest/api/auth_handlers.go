package api

import (
	"errors"
	"net/http"

	"github.com/payvue/payvue-backend/pkg/domain/user"
	"github.com/payvue/payvue-backend/pkg/rest/entities"
)

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req entities.RegisterRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	u, err := h.deps.Users.Register(r.Context(), req.ToDomain())
	switch {
	case errors.Is(err, user.ErrEmailAlreadyExists):
		respondError(w, http.StatusConflict, "email_already_exists", "El correo ya está registrado")
		return
	case errors.Is(err, user.ErrWeakPassword):
		respondError(w, http.StatusBadRequest, "weak_password", "La contraseña debe tener al menos 6 caracteres")
		return
	case err != nil:
		respondError(w, http.StatusInternalServerError, "register_failed", "No se pudo registrar el usuario")
		return
	}

	respondJSON(w, http.StatusCreated, entities.AuthResponse{
		Message: "Usuario registrado exitosamente",
		UserID:  u.ID,
		Email:   u.Email,
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req entities.LoginRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	u, err := h.deps.Users.Login(r.Context(), req.ToDomain())
	if errors.Is(err, user.ErrInvalidCredentials) {
		respondError(w, http.StatusUnauthorized, "invalid_credentials", "Correo o contraseña incorrectos")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "login_failed", "No se pudo iniciar sesión")
		return
	}

	token, err := h.deps.Tokens.Generate(u.ID, u.Email)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "token_failed", "No se pudo crear la sesión")
		return
	}

	respondJSON(w, http.StatusOK, entities.AuthResponse{
		Message: "Inicio de sesión exitoso",
		UserID:  u.ID,
		Email:   u.Email,
		Token:   token,
	})
}

// logout: el token es autocontenido (JWT), así que cerrar sesión consiste en
// que el cliente lo descarte. El endpoint existe para mantener el contrato.
func (h *Handler) logout(w http.ResponseWriter, _ *http.Request) {
	respondMessage(w, http.StatusOK, "Sesión cerrada exitosamente")
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var req entities.ChangePasswordRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	err := h.deps.Users.ChangePassword(r.Context(), currentUserID(r), req.CurrentPassword, req.NewPassword)
	switch {
	case errors.Is(err, user.ErrInvalidCredentials):
		respondError(w, http.StatusUnauthorized, "invalid_current_password", "La contraseña actual no es correcta")
		return
	case errors.Is(err, user.ErrWeakPassword):
		respondError(w, http.StatusBadRequest, "weak_password", "La nueva contraseña debe tener al menos 6 caracteres")
		return
	case err != nil:
		respondError(w, http.StatusInternalServerError, "change_password_failed", "No se pudo cambiar la contraseña")
		return
	}
	respondMessage(w, http.StatusOK, "Contraseña actualizada exitosamente")
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]int{"user_id": currentUserID(r)})
}
