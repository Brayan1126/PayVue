// Package api expone los casos de uso de PayVue como una API REST.
package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-playground/validator/v10"
	"github.com/payvue/payvue-backend/pkg/auth"
	"github.com/payvue/payvue-backend/pkg/domain/debt"
	"github.com/payvue/payvue-backend/pkg/domain/income"
	"github.com/payvue/payvue-backend/pkg/domain/payment"
	"github.com/payvue/payvue-backend/pkg/domain/user"
	"github.com/payvue/payvue-backend/pkg/utils/fileupload"
)

// Dependencies son los servicios que necesita la capa HTTP. Todos son
// interfaces, así que en las pruebas se pueden sustituir.
type Dependencies struct {
	Users    user.Service
	Incomes  income.Service
	Debts    debt.Service
	Payments payment.Service
	Tokens   auth.TokenService
	Storage  fileupload.Storage
}

// Handler agrupa los manejadores HTTP; cada endpoint es un método.
type Handler struct {
	deps     Dependencies
	validate *validator.Validate
}

// NewHandler crea el Handler con sus dependencias.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{deps: deps, validate: validator.New()}
}

// Router construye las rutas de la API.
func (h *Handler) Router(allowedOrigins []string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK - PayVue API Server"))
	})

	// Rutas públicas
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.register)
		r.Post("/login", h.login)
		r.Post("/logout", h.logout)
		r.With(h.requireAuth).Get("/me", h.me)
		r.With(h.requireAuth).Post("/change-password", h.changePassword)
	})

	// Rutas protegidas: requieren "Authorization: Bearer <token>"
	r.Route("/finances", func(r chi.Router) {
		r.With(h.requireAuthOrQueryToken).Get("/payment/receipt/{filename}", h.getReceipt)

		r.Group(func(r chi.Router) {
			r.Use(h.requireAuth)

			r.Get("/income", h.listIncomes)
			r.Post("/income", h.createIncome)
			r.Get("/income/{id}", h.getIncome)
			r.Put("/income/{id}", h.updateIncome)
			r.Delete("/income/{id}", h.deleteIncome)

			r.Get("/debt", h.listDebts)
			r.Post("/debt", h.createDebt)
			r.Get("/debt/{id}", h.getDebt)
			r.Put("/debt/{id}", h.updateDebt)
			r.Delete("/debt/{id}", h.deleteDebt)

			r.Get("/payment", h.listPayments)
			r.Post("/payment", h.createPayment)
			r.Delete("/payment/{id}", h.deletePayment)
		})
	})

	return r
}
