// Package auth emite y valida los tokens de sesión (JWT firmados con HMAC-SHA256).
package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken se devuelve cuando el token falta, está mal firmado o expiró.
var ErrInvalidToken = errors.New("invalid or expired token")

// Claims son los datos del usuario que viajan dentro del token.
type Claims struct {
	UserID int
	Email  string
}

// TokenService abstrae la emisión y validación de tokens. Los handlers HTTP
// dependen de esta interfaz, no de la librería JWT concreta.
type TokenService interface {
	Generate(userID int, email string) (string, error)
	Validate(token string) (*Claims, error)
}

type jwtService struct {
	secret []byte
	ttl    time.Duration
	issuer string
	now    func() time.Time
}

// NewJWTService crea un TokenService que firma con secret y cuyos tokens
// duran ttl.
func NewJWTService(secret string, ttl time.Duration) TokenService {
	return &jwtService{secret: []byte(secret), ttl: ttl, issuer: "payvue-api", now: time.Now}
}

type payvueClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (s *jwtService) Generate(userID int, email string) (string, error) {
	now := s.now()
	claims := payvueClaims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(userID),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("signing token: %w", err)
	}
	return signed, nil
}

func (s *jwtService) Validate(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &payvueClaims{}, func(t *jwt.Token) (interface{}, error) {
		return s.secret, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(*payvueClaims)
	if !ok {
		return nil, ErrInvalidToken
	}
	userID, err := strconv.Atoi(claims.Subject)
	if err != nil || userID <= 0 {
		return nil, ErrInvalidToken
	}
	return &Claims{UserID: userID, Email: claims.Email}, nil
}
