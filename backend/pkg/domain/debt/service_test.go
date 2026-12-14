package debt

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	items  map[int]*Debt
	nextID int
}

func newFakeRepo() *fakeRepo { return &fakeRepo{items: map[int]*Debt{}, nextID: 1} }

func (f *fakeRepo) CreateDebt(_ context.Context, d *Debt) (*Debt, error) {
	d.ID = f.nextID
	f.nextID++
	f.items[d.ID] = d
	return d, nil
}

func (f *fakeRepo) GetDebtsByUserID(_ context.Context, userID int) ([]Debt, error) {
	out := []Debt{}
	for _, d := range f.items {
		if d.UserID == userID {
			out = append(out, *d)
		}
	}
	return out, nil
}

func (f *fakeRepo) GetDebtByID(_ context.Context, id int) (*Debt, error) {
	if d, ok := f.items[id]; ok {
		copy := *d
		return &copy, nil
	}
	return nil, ErrDebtNotFound
}

func (f *fakeRepo) UpdateDebt(_ context.Context, d *Debt) (*Debt, error) {
	f.items[d.ID] = d
	return d, nil
}

func (f *fakeRepo) DeleteDebt(_ context.Context, id int) error {
	delete(f.items, id)
	return nil
}

func validRequest(userID int) CreateDebtRequest {
	return CreateDebtRequest{
		UserID: userID, Name: "Tarjeta Visa", TotalAmount: 2400000, RemainingAmount: 1600000,
		DueDate: "2027-05-15", InterestRate: 2.1, NumInstallments: 12, InstallmentAmount: 200000, PaymentDay: 15,
	}
}

func TestUT10_CreateDebtValid(t *testing.T) {
	d, err := New(newFakeRepo()).CreateDebt(context.Background(), validRequest(1))
	if err != nil {
		t.Fatalf("CreateDebt: %v", err)
	}
	if d.ID <= 0 || d.Paid || d.DueDate.Format("2006-01-02") != "2027-05-15" {
		t.Errorf("deuda creada incorrecta: %+v", d)
	}
}

func TestUT11_CreateDebtRejectsInvalidData(t *testing.T) {
	mutations := map[string]func(*CreateDebtRequest){
		"fecha inválida":              func(r *CreateDebtRequest) { r.DueDate = "invalid" },
		"nombre vacío":                func(r *CreateDebtRequest) { r.Name = "" },
		"total cero":                  func(r *CreateDebtRequest) { r.TotalAmount = 0 },
		"restante mayor que el total": func(r *CreateDebtRequest) { r.RemainingAmount = 3000000 },
		"día de pago 32":              func(r *CreateDebtRequest) { r.PaymentDay = 32 },
		"cuota cero":                  func(r *CreateDebtRequest) { r.InstallmentAmount = 0 },
		"interés negativo":            func(r *CreateDebtRequest) { r.InterestRate = -1 },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			req := validRequest(1)
			mutate(&req)
			if _, err := New(newFakeRepo()).CreateDebt(context.Background(), req); !errors.Is(err, ErrInvalidDebtData) {
				t.Errorf("err = %v, se esperaba ErrInvalidDebtData", err)
			}
		})
	}
}

func TestUT12_RemainingPaymentsRoundsUp(t *testing.T) {
	cases := []struct {
		remaining, installment float64
		want                   int
	}{
		{1000, 200, 5},
		{1100, 200, 6}, // queda una cuota parcial
		{0, 200, 0},
		{500, 0, 0}, // sin cuota definida
	}
	for _, c := range cases {
		d := Debt{RemainingAmount: c.remaining, InstallmentAmount: c.installment}
		if got := d.RemainingPayments(); got != c.want {
			t.Errorf("RemainingPayments(%v/%v) = %d, se esperaba %d", c.remaining, c.installment, got, c.want)
		}
	}
}

func TestUT13_OtherUserCannotAccessDebt(t *testing.T) {
	repo := newFakeRepo()
	svc := New(repo)
	ctx := context.Background()
	d, _ := svc.CreateDebt(ctx, validRequest(1))

	if _, err := svc.GetDebt(ctx, 2, d.ID); !errors.Is(err, ErrDebtNotFound) {
		t.Errorf("Get: err = %v", err)
	}
	upd := UpdateDebtRequest{Name: "Hackeada", TotalAmount: 1, RemainingAmount: 0, DueDate: "2027-01-01", NumInstallments: 1, InstallmentAmount: 1, PaymentDay: 1}
	if _, err := svc.UpdateDebt(ctx, 2, d.ID, upd); !errors.Is(err, ErrDebtNotFound) {
		t.Errorf("Update: err = %v", err)
	}
	if err := svc.DeleteDebt(ctx, 2, d.ID); !errors.Is(err, ErrDebtNotFound) {
		t.Errorf("Delete: err = %v", err)
	}
	if repo.items[d.ID].Name != "Tarjeta Visa" {
		t.Error("la deuda fue modificada por otro usuario")
	}
}

func TestUT14_UpdateDebtToZeroMarksItPaid(t *testing.T) {
	svc := New(newFakeRepo())
	ctx := context.Background()
	d, _ := svc.CreateDebt(ctx, validRequest(1))

	updated, err := svc.UpdateDebt(ctx, 1, d.ID, UpdateDebtRequest{
		Name: d.Name, TotalAmount: d.TotalAmount, RemainingAmount: 0, DueDate: "2027-05-15",
		NumInstallments: 12, InstallmentAmount: 200000, PaymentDay: 15,
	})
	if err != nil {
		t.Fatalf("UpdateDebt: %v", err)
	}
	if !updated.Paid {
		t.Error("una deuda con saldo 0 debe quedar pagada")
	}
	if updated.UpdatedAt.Before(time.Now().Add(-time.Minute)) {
		t.Error("UpdatedAt no se actualizó")
	}
}
