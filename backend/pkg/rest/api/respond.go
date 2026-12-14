package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/payvue/payvue-backend/pkg/rest/entities"
)

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	respondJSON(w, status, entities.ErrorResponse{Error: code, Message: message})
}

func respondMessage(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, entities.MessageResponse{Message: message})
}

// decodeAndValidate lee el JSON del cuerpo y aplica las reglas `validate`.
// Si falla, ya respondió 400 y devuelve false.
func (h *Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "El cuerpo de la petición no es JSON válido")
		return false
	}
	if err := h.validate.Struct(dst); err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return false
	}
	return true
}

// pathID lee el parámetro {id} de la URL. Si no es un entero positivo,
// ya respondió 400 y devuelve false.
func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid_id", "El id debe ser un número positivo")
		return 0, false
	}
	return id, true
}
