package income

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct {
	items  map[int]*Income
	nextID int
}

func newFakeRepo() *fakeRepo { return &fakeRepo{items: map[int]*Income{}, nextID: 1} }

func (f *fakeRepo) CreateIncome(_ context.Context, i *Income) (*Income, error) {
	i.ID = f.nextID
	f.nextID++
	f.items[i.ID] = i
	return i, nil
}

func (f *fakeRepo) GetIncomesByUserID(_ context.Context, userID int) ([]Income, error) {
	out := []Income{}
	for _, i := range f.items {
		if i.UserID == userID {
			out = append(out, *i)
		}
	}
	return out, nil
}

func (f *fakeRepo) GetIncomeByID(_ context.Context, id int) (*Income, error) {
	if i, ok := f.items[id]; ok {
		copy := *i
		return &copy, nil
	}
	return nil, ErrIncomeNotFound
}

func (f *fakeRepo) UpdateIncome(_ context.Context, i *Income) (*Income, error) {
	f.items[i.ID] = i
	return i, nil
}

func (f *fakeRepo) DeleteIncome(_ context.Context, id int) error {
	delete(f.items, id)
	return nil
}

const ownerID, otherUserID = 1, 2

func seed(t *testing.T) (Service, *fakeRepo, *Income) {
	t.Helper()
	repo := newFakeRepo()
	svc := New(repo)
	inc, err := svc.CreateIncome(context.Background(), CreateIncomeRequest{UserID: ownerID, Amount: 3500000, Source: "Salario", Date: "2026-11-01"})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return svc, repo, inc
}

func TestUT06_CreateIncomeValid(t *testing.T) {
	_, repo, inc := seed(t)
	if inc.ID <= 0 || inc.UserID != ownerID || inc.Date.Format("2006-01-02") != "2026-11-01" {
		t.Errorf("ingreso creado incorrecto: %+v", inc)
	}
	if len(repo.items) != 1 {
		t.Errorf("se esperaba 1 ingreso guardado, hay %d", len(repo.items))
	}
}

func TestUT07_CreateIncomeRejectsInvalidData(t *testing.T) {
	cases := map[string]CreateIncomeRequest{
		"monto cero":        {UserID: ownerID, Amount: 0, Source: "Salario", Date: "2026-11-01"},
		"monto negativo":    {UserID: ownerID, Amount: -10, Source: "Salario", Date: "2026-11-01"},
		"fuente vacía":      {UserID: ownerID, Amount: 100, Source: "   ", Date: "2026-11-01"},
		"fecha inválida":    {UserID: ownerID, Amount: 100, Source: "Salario", Date: "01/11/2026"},
		"fecha inexistente": {UserID: ownerID, Amount: 100, Source: "Salario", Date: "2026-02-30"},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := New(newFakeRepo()).CreateIncome(context.Background(), req); !errors.Is(err, ErrInvalidIncomeData) {
				t.Errorf("err = %v, se esperaba ErrInvalidIncomeData", err)
			}
		})
	}
}

func TestUT08_OtherUserCannotReadUpdateOrDeleteIncome(t *testing.T) {
	svc, repo, inc := seed(t)
	ctx := context.Background()

	if _, err := svc.GetIncome(ctx, otherUserID, inc.ID); !errors.Is(err, ErrIncomeNotFound) {
		t.Errorf("Get: err = %v, se esperaba ErrIncomeNotFound", err)
	}
	if _, err := svc.UpdateIncome(ctx, otherUserID, inc.ID, UpdateIncomeRequest{Amount: 1, Source: "x", Date: "2026-11-02"}); !errors.Is(err, ErrIncomeNotFound) {
		t.Errorf("Update: err = %v, se esperaba ErrIncomeNotFound", err)
	}
	if err := svc.DeleteIncome(ctx, otherUserID, inc.ID); !errors.Is(err, ErrIncomeNotFound) {
		t.Errorf("Delete: err = %v, se esperaba ErrIncomeNotFound", err)
	}
	if repo.items[inc.ID].Amount != 3500000 {
		t.Error("el ingreso fue modificado por otro usuario")
	}
}

func TestUT09_OwnerCanUpdateAndDeleteIncome(t *testing.T) {
	svc, repo, inc := seed(t)
	ctx := context.Background()

	updated, err := svc.UpdateIncome(ctx, ownerID, inc.ID, UpdateIncomeRequest{Amount: 4000000, Source: "Salario + bono", Date: "2026-11-15"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Amount != 4000000 || updated.Source != "Salario + bono" {
		t.Errorf("actualización incorrecta: %+v", updated)
	}
	if err := svc.DeleteIncome(ctx, ownerID, inc.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if len(repo.items) != 0 {
		t.Error("el ingreso no se eliminó")
	}
}
