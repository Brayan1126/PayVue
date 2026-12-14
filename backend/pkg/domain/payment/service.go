package payment

import (
	"context"
	"errors"
	"time"

	"github.com/payvue/payvue-backend/pkg/domain/common"
	"github.com/payvue/payvue-backend/pkg/domain/debt"
)

// Service define los casos de uso de pagos. Todas las operaciones reciben el
// userID autenticado y solo actúan sobre sus propios registros.
type Service interface {
	CreatePayment(ctx context.Context, request CreatePaymentRequest, receiptFilename string) (*Payment, error)
	GetPaymentsByUserID(ctx context.Context, userID int) ([]PaymentWithDebt, error)
	DeletePayment(ctx context.Context, userID, id int) error
	// CanAccessReceipt indica si el recibo pertenece a un pago del usuario.
	CanAccessReceipt(ctx context.Context, userID int, filename string) bool
}

type service struct {
	repo  Repository
	debts DebtFinder
	now   func() time.Time
}

// New crea el servicio de pagos. Necesita su repositorio y un buscador de
// deudas para validar a qué deuda se abona.
func New(repo Repository, debts DebtFinder) Service {
	return &service{repo: repo, debts: debts, now: time.Now}
}

func (s *service) CreatePayment(ctx context.Context, request CreatePaymentRequest, receiptFilename string) (*Payment, error) {
	date := s.now()
	if request.Date != "" {
		parsed, err := common.ParseDate(request.Date)
		if err != nil {
			return nil, ErrInvalidPaymentData
		}
		date = parsed
	}

	now := s.now()
	payment := &Payment{
		UserID:          request.UserID,
		Amount:          request.Amount,
		DebtID:          request.DebtID,
		ReceiptFilename: receiptFilename,
		Date:            date,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := payment.Validate(); err != nil {
		return nil, err
	}

	// La deuda debe existir, ser del mismo usuario y no estar saldada.
	d, err := s.debts.GetDebtByID(ctx, request.DebtID)
	if err != nil {
		if errors.Is(err, debt.ErrDebtNotFound) {
			return nil, ErrDebtNotFound
		}
		return nil, err
	}
	if !common.IsOwnedBy(d, request.UserID) {
		return nil, ErrDebtNotFound
	}
	if d.Paid || d.RemainingAmount <= 0 {
		return nil, ErrDebtAlreadyPaid
	}

	return s.repo.CreatePayment(ctx, payment)
}

func (s *service) GetPaymentsByUserID(ctx context.Context, userID int) ([]PaymentWithDebt, error) {
	return s.repo.GetPaymentsByUserID(ctx, userID)
}

func (s *service) DeletePayment(ctx context.Context, userID, id int) error {
	payment, err := s.repo.GetPaymentByID(ctx, id)
	if err != nil {
		return err
	}
	if !common.IsOwnedBy(payment, userID) {
		return ErrPaymentNotFound
	}
	return s.repo.DeletePayment(ctx, payment)
}

func (s *service) CanAccessReceipt(ctx context.Context, userID int, filename string) bool {
	if filename == "" {
		return false
	}
	payment, err := s.repo.GetPaymentByReceipt(ctx, filename)
	if err != nil {
		return false
	}
	return common.IsOwnedBy(payment, userID)
}
