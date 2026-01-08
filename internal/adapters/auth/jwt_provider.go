package auth

import (
	"applehub-api/internal/pkg/conv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTProvider struct {
	secret  []byte
	issuer  string
	expires time.Duration
}

func NewJWTProvider(secret string, issuer string, expires time.Duration) *JWTProvider {
	return &JWTProvider{
		secret:  []byte(secret),
		issuer:  issuer,
		expires: expires,
	}
}

type accessClaims struct {
	Role string `json:"role"`
	ID   uint64 `json:"id"`
	jwt.RegisteredClaims
}

func (p *JWTProvider) GenerateAccessToken(userID uint64, role string) (string, error) {
	now := time.Now()

	claims := accessClaims{
		Role: role,
		ID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   conv.Uint64ToString(userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.expires)),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(p.secret)
}
