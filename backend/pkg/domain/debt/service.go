package debt

import (
	"context"
	"time"

	"github.com/payvue/payvue-backend/pkg/domain/common"
)

// Service define los casos de uso de deudas. Todas las operaciones reciben
// el userID autenticado y solo actúan sobre sus propios registros.
type Service interface {
	CreateDebt(ctx context.Context, request CreateDebtRequest) (*Debt, error)
	GetDebtsByUserID(ctx context.Context, userID int) ([]Debt, error)
	GetDebt(ctx context.Context, userID, id int) (*Debt, error)
	UpdateDebt(ctx context.Context, userID, id int, request UpdateDebtRequest) (*Debt, error)
	DeleteDebt(ctx context.Context, userID, id int) error
}

type service struct {
	repo Repository
	now  func() time.Time
}

// New crea el servicio de deudas con su repositorio (inyección de dependencias).
func New(repo Repository) Service {
	return &service{repo: repo, now: time.Now}
}

func (s *service) CreateDebt(ctx context.Context, request CreateDebtRequest) (*Debt, error) {
	dueDate, err := common.ParseDate(request.DueDate)
	if err != nil {
		return nil, ErrInvalidDebtData
	}

	now := s.now()
	debt := &Debt{
		UserID:            request.UserID,
		Name:              request.Name,
		TotalAmount:       request.TotalAmount,
		RemainingAmount:   request.RemainingAmount,
		DueDate:           dueDate,
		InterestRate:      request.InterestRate,
		NumInstallments:   request.NumInstallments,
		InstallmentAmount: request.InstallmentAmount,
		PaymentDay:        request.PaymentDay,
		Paid:              request.RemainingAmount == 0,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := debt.Validate(); err != nil {
		return nil, err
	}

	return s.repo.CreateDebt(ctx, debt)
}

func (s *service) GetDebtsByUserID(ctx context.Context, userID int) ([]Debt, error) {
	return s.repo.GetDebtsByUserID(ctx, userID)
}

// GetDebt devuelve la deuda solo si pertenece al usuario. Si es de otro
// usuario responde "no encontrada" para no revelar que existe.
func (s *service) GetDebt(ctx context.Context, userID, id int) (*Debt, error) {
	debt, err := s.repo.GetDebtByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !common.IsOwnedBy(debt, userID) {
		return nil, ErrDebtNotFound
	}
	return debt, nil
}

func (s *service) UpdateDebt(ctx context.Context, userID, id int, request UpdateDebtRequest) (*Debt, error) {
	debt, err := s.GetDebt(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	dueDate, err := common.ParseDate(request.DueDate)
	if err != nil {
		return nil, ErrInvalidDebtData
	}

	debt.Name = request.Name
	debt.TotalAmount = request.TotalAmount
	debt.RemainingAmount = request.RemainingAmount
	debt.DueDate = dueDate
	debt.InterestRate = request.InterestRate
	debt.NumInstallments = request.NumInstallments
	debt.InstallmentAmount = request.InstallmentAmount
	debt.PaymentDay = request.PaymentDay
	debt.Paid = request.Paid || request.RemainingAmount == 0
	debt.UpdatedAt = s.now()
	if err := debt.Validate(); err != nil {
		return nil, err
	}

	return s.repo.UpdateDebt(ctx, debt)
}

func (s *service) DeleteDebt(ctx context.Context, userID, id int) error {
	if _, err := s.GetDebt(ctx, userID, id); err != nil {
		return err
	}
	return s.repo.DeleteDebt(ctx, id)
}
