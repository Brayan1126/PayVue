package user

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeRepo es un repositorio en memoria que implementa Repository.
type fakeRepo struct {
	byEmail map[string]*User
	nextID  int
}

func newFakeRepo() *fakeRepo { return &fakeRepo{byEmail: map[string]*User{}, nextID: 1} }

func (f *fakeRepo) CreateUser(_ context.Context, u *User) (*User, error) {
	u.ID = f.nextID
	f.nextID++
	f.byEmail[u.Email] = u
	return u, nil
}

func (f *fakeRepo) GetUserByEmail(_ context.Context, email string) (*User, error) {
	if u, ok := f.byEmail[email]; ok {
		return u, nil
	}
	return nil, ErrUserNotFound
}

func (f *fakeRepo) GetUserByID(_ context.Context, id int) (*User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (f *fakeRepo) UpdatePassword(ctx context.Context, id int, hash string, at time.Time) error {
	u, err := f.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	u.PasswordHash = hash
	u.UpdatedAt = at
	return nil
}

func TestUT25_ChangePasswordRequiresCurrentPassword(t *testing.T) {
	svc := New(newFakeRepo())
	ctx := context.Background()
	u, _ := svc.Register(ctx, RegisterRequest{Email: "ana@mail.com", Password: "secreto123"})

	if err := svc.ChangePassword(ctx, u.ID, "equivocada", "nuevaClave1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("contraseña actual errónea: err = %v", err)
	}
	if err := svc.ChangePassword(ctx, u.ID, "secreto123", "123"); !errors.Is(err, ErrWeakPassword) {
		t.Errorf("nueva contraseña corta: err = %v", err)
	}
	if err := svc.ChangePassword(ctx, u.ID, "secreto123", "nuevaClave1"); err != nil {
		t.Fatalf("cambio válido: %v", err)
	}
	if _, err := svc.Login(ctx, LoginRequest{Email: "ana@mail.com", Password: "secreto123"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Error("la contraseña anterior todavía funciona")
	}
	if _, err := svc.Login(ctx, LoginRequest{Email: "ana@mail.com", Password: "nuevaClave1"}); err != nil {
		t.Errorf("la nueva contraseña no funciona: %v", err)
	}
}

func TestUT01_RegisterHashesPasswordAndNormalizesEmail(t *testing.T) {
	svc := New(newFakeRepo())

	u, err := svc.Register(context.Background(), RegisterRequest{Email: "  Ana@Mail.COM ", Password: "secreto123"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.ID <= 0 {
		t.Errorf("ID = %d, se esperaba > 0", u.ID)
	}
	if u.Email != "ana@mail.com" {
		t.Errorf("Email = %q, se esperaba normalizado", u.Email)
	}
	if u.PasswordHash == "" || u.PasswordHash == "secreto123" {
		t.Error("la contraseña no se guardó como hash")
	}
}

func TestUT02_RegisterRejectsDuplicateEmail(t *testing.T) {
	svc := New(newFakeRepo())
	ctx := context.Background()
	if _, err := svc.Register(ctx, RegisterRequest{Email: "ana@mail.com", Password: "secreto123"}); err != nil {
		t.Fatal(err)
	}

	_, err := svc.Register(ctx, RegisterRequest{Email: "ANA@mail.com", Password: "otraClave1"})
	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Errorf("err = %v, se esperaba ErrEmailAlreadyExists", err)
	}
}

func TestUT03_RegisterRejectsShortPassword(t *testing.T) {
	_, err := New(newFakeRepo()).Register(context.Background(), RegisterRequest{Email: "a@b.co", Password: "123"})
	if !errors.Is(err, ErrWeakPassword) {
		t.Errorf("err = %v, se esperaba ErrWeakPassword", err)
	}
}

func TestUT04_LoginWithValidCredentials(t *testing.T) {
	svc := New(newFakeRepo())
	ctx := context.Background()
	created, _ := svc.Register(ctx, RegisterRequest{Email: "ana@mail.com", Password: "secreto123"})

	u, err := svc.Login(ctx, LoginRequest{Email: "Ana@mail.com", Password: "secreto123"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if u.ID != created.ID {
		t.Errorf("ID = %d, se esperaba %d", u.ID, created.ID)
	}
}

func TestUT05_LoginFailsWithSameErrorForWrongPasswordOrUnknownEmail(t *testing.T) {
	svc := New(newFakeRepo())
	ctx := context.Background()
	_, _ = svc.Register(ctx, RegisterRequest{Email: "ana@mail.com", Password: "secreto123"})

	cases := map[string]LoginRequest{
		"contraseña incorrecta": {Email: "ana@mail.com", Password: "equivocada"},
		"email inexistente":     {Email: "nadie@mail.com", Password: "secreto123"},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.Login(ctx, req); !errors.Is(err, ErrInvalidCredentials) {
				t.Errorf("err = %v, se esperaba ErrInvalidCredentials", err)
			}
		})
	}
}
