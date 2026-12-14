package api

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const userIDKey contextKey = "userID"

// requireAuth exige un token válido en el header Authorization.
func (h *Handler) requireAuth(next http.Handler) http.Handler {
	return h.authenticate(next, false)
}

// requireAuthOrQueryToken acepta además ?token=..., necesario para mostrar
// recibos en <img src> o abrirlos en una pestaña, donde no se pueden enviar headers.
func (h *Handler) requireAuthOrQueryToken(next http.Handler) http.Handler {
	return h.authenticate(next, true)
}

func (h *Handler) authenticate(next http.Handler, allowQuery bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" && allowQuery {
			token = r.URL.Query().Get("token")
		}
		if token == "" {
			respondError(w, http.StatusUnauthorized, "missing_token", "Debes iniciar sesión")
			return
		}

		claims, err := h.deps.Tokens.Validate(token)
		if err != nil {
			respondError(w, http.StatusUnauthorized, "invalid_token", "La sesión expiró o no es válida")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if len(header) > 7 && strings.EqualFold(header[:7], "Bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return ""
}

// currentUserID devuelve el usuario autenticado que dejó el middleware.
func currentUserID(r *http.Request) int {
	id, _ := r.Context().Value(userIDKey).(int)
	return id
}
