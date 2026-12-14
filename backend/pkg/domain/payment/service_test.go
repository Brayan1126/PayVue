package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/payvue/payvue-backend/pkg/domain/debt"
)

type fakeRepo struct {
	items  map[int]*Payment
	nextID int
}

func newFakeRepo() *fakeRepo { return &fakeRepo{items: map[int]*Payment{}, nextID: 1} }

func (f *fakeRepo) CreatePayment(_ context.Context, p *Payment) (*Payment, error) {
	p.ID = f.nextID
	f.nextID++
	f.items[p.ID] = p
	return p, nil
}

func (f *fakeRepo) GetPaymentsByUserID(_ context.Context, userID int) ([]PaymentWithDebt, error) {
	out := []PaymentWithDebt{}
	for _, p := range f.items {
		if p.UserID == userID {
			out = append(out, PaymentWithDebt{Payment: *p})
		}
	}
	return out, nil
}

func (f *fakeRepo) GetPaymentByID(_ context.Context, id int) (*Payment, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, ErrPaymentNotFound
}

func (f *fakeRepo) DeletePayment(_ context.Context, p *Payment) error {
	delete(f.items, p.ID)
	return nil
}

func (f *fakeRepo) GetPaymentByReceipt(_ context.Context, filename string) (*Payment, error) {
	for _, p := range f.items {
		if p.ReceiptFilename == filename {
			return p, nil
		}
	}
	return nil, ErrPaymentNotFound
}

// fakeDebts implementa DebtFinder.
type fakeDebts map[int]*debt.Debt

func (f fakeDebts) GetDebtByID(_ context.Context, id int) (*debt.Debt, error) {
	if d, ok := f[id]; ok {
		return d, nil
	}
	return nil, debt.ErrDebtNotFound
}

func setup() (Service, *fakeRepo) {
	debts := fakeDebts{
		10: {ID: 10, UserID: 1, RemainingAmount: 1600000, InstallmentAmount: 200000},
		20: {ID: 20, UserID: 2, RemainingAmount: 500000, InstallmentAmount: 100000},
		30: {ID: 30, UserID: 1, RemainingAmount: 0, Paid: true},
	}
	repo := newFakeRepo()
	return New(repo, debts), repo
}

func TestUT15_CreatePaymentOnOwnDebt(t *testing.T) {
	svc, repo := setup()
	p, err := svc.CreatePayment(context.Background(), CreatePaymentRequest{UserID: 1, Amount: 200000, DebtID: 10, Date: "2026-11-07"}, "recibo.pdf")
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}
	if p.ID <= 0 || !p.HasReceipt() || len(repo.items) != 1 {
		t.Errorf("pago creado incorrecto: %+v", p)
	}
}

func TestUT16_CreatePaymentRejectsInvalidCases(t *testing.T) {
	cases := []struct {
		name string
		req  CreatePaymentRequest
		want error
	}{
		{"monto cero", CreatePaymentRequest{UserID: 1, Amount: 0, DebtID: 10}, ErrInvalidPaymentData},
		{"fecha inválida", CreatePaymentRequest{UserID: 1, Amount: 100, DebtID: 10, Date: "7/11/2026"}, ErrInvalidPaymentData},
		{"deuda inexistente", CreatePaymentRequest{UserID: 1, Amount: 100, DebtID: 99}, ErrDebtNotFound},
		{"deuda de otro usuario", CreatePaymentRequest{UserID: 1, Amount: 100, DebtID: 20}, ErrDebtNotFound},
		{"deuda ya saldada", CreatePaymentRequest{UserID: 1, Amount: 100, DebtID: 30}, ErrDebtAlreadyPaid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc, repo := setup()
			if _, err := svc.CreatePayment(context.Background(), c.req, ""); !errors.Is(err, c.want) {
				t.Errorf("err = %v, se esperaba %v", err, c.want)
			}
			if len(repo.items) != 0 {
				t.Error("no se debía guardar el pago")
			}
		})
	}
}

func TestUT17_OnlyOwnerCanDeletePaymentOrSeeReceipt(t *testing.T) {
	svc, repo := setup()
	ctx := context.Background()
	p, _ := svc.CreatePayment(ctx, CreatePaymentRequest{UserID: 1, Amount: 100, DebtID: 10}, "123_recibo.png")

	if svc.CanAccessReceipt(ctx, 2, "123_recibo.png") {
		t.Error("otro usuario no debe ver el recibo")
	}
	if !svc.CanAccessReceipt(ctx, 1, "123_recibo.png") {
		t.Error("el dueño debe poder ver su recibo")
	}
	if err := svc.DeletePayment(ctx, 2, p.ID); !errors.Is(err, ErrPaymentNotFound) {
		t.Errorf("Delete por otro usuario: err = %v", err)
	}
	if err := svc.DeletePayment(ctx, 1, p.ID); err != nil || len(repo.items) != 0 {
		t.Errorf("Delete por el dueño: err = %v, quedan %d pagos", err, len(repo.items))
	}
}
