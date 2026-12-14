package auth

import (
	"errors"
	"testing"
	"time"
)

func TestUT18_GenerateAndValidateToken(t *testing.T) {
	svc := NewJWTService("secreto-de-prueba", time.Hour)

	token, err := svc.Generate(7, "ana@mail.com")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	claims, err := svc.Validate(token)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if claims.UserID != 7 || claims.Email != "ana@mail.com" {
		t.Errorf("claims = %+v", claims)
	}
}

func TestUT19_RejectsTamperedExpiredOrForeignTokens(t *testing.T) {
	svc := NewJWTService("secreto-de-prueba", time.Hour)
	valid, _ := svc.Generate(7, "ana@mail.com")

	expiredSvc := NewJWTService("secreto-de-prueba", time.Hour).(*jwtService)
	expiredSvc.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _ := expiredSvc.Generate(7, "ana@mail.com")

	foreign, _ := NewJWTService("otro-secreto", time.Hour).Generate(7, "ana@mail.com")

	cases := map[string]string{
		"vacío":            "",
		"basura":           "no-es-un-jwt",
		"firma alterada":   valid[:len(valid)-2] + "xx",
		"expirado":         expired,
		"firmado con otro": foreign,
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.Validate(token); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("err = %v, se esperaba ErrInvalidToken", err)
			}
		})
	}
}
