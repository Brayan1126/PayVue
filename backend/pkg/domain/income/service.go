package income

import (
	"context"
	"time"

	"github.com/payvue/payvue-backend/pkg/domain/common"
)

// Service define los casos de uso de ingresos. Todas las operaciones
// reciben el userID autenticado y solo actúan sobre sus propios registros.
type Service interface {
	CreateIncome(ctx context.Context, request CreateIncomeRequest) (*Income, error)
	GetIncomesByUserID(ctx context.Context, userID int) ([]Income, error)
	GetIncome(ctx context.Context, userID, id int) (*Income, error)
	UpdateIncome(ctx context.Context, userID, id int, request UpdateIncomeRequest) (*Income, error)
	DeleteIncome(ctx context.Context, userID, id int) error
}

type service struct {
	repo Repository
	now  func() time.Time
}

// New crea el servicio de ingresos con su repositorio (inyección de dependencias).
func New(repo Repository) Service {
	return &service{repo: repo, now: time.Now}
}

func (s *service) CreateIncome(ctx context.Context, request CreateIncomeRequest) (*Income, error) {
	date, err := common.ParseDate(request.Date)
	if err != nil {
		return nil, ErrInvalidIncomeData
	}

	now := s.now()
	income := &Income{
		UserID:    request.UserID,
		Amount:    request.Amount,
		Source:    request.Source,
		Date:      date,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := income.Validate(); err != nil {
		return nil, err
	}

	return s.repo.CreateIncome(ctx, income)
}

func (s *service) GetIncomesByUserID(ctx context.Context, userID int) ([]Income, error) {
	return s.repo.GetIncomesByUserID(ctx, userID)
}

// GetIncome devuelve el ingreso solo si pertenece al usuario. Si es de otro
// usuario responde "no encontrado" para no revelar que existe.
func (s *service) GetIncome(ctx context.Context, userID, id int) (*Income, error) {
	income, err := s.repo.GetIncomeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !common.IsOwnedBy(income, userID) {
		return nil, ErrIncomeNotFound
	}
	return income, nil
}

func (s *service) UpdateIncome(ctx context.Context, userID, id int, request UpdateIncomeRequest) (*Income, error) {
	income, err := s.GetIncome(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	date, err := common.ParseDate(request.Date)
	if err != nil {
		return nil, ErrInvalidIncomeData
	}

	income.Amount = request.Amount
	income.Source = request.Source
	income.Date = date
	income.UpdatedAt = s.now()
	if err := income.Validate(); err != nil {
		return nil, err
	}

	return s.repo.UpdateIncome(ctx, income)
}

func (s *service) DeleteIncome(ctx context.Context, userID, id int) error {
	if _, err := s.GetIncome(ctx, userID, id); err != nil {
		return err
	}
	return s.repo.DeleteIncome(ctx, id)
}
