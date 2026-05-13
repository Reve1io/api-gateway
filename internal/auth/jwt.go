package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(
	secret string,
	sub string,
	roles []string,
	permissions []string,
) (string, error) {

	claims := Claims{
		Sub:         sub,
		Roles:       roles,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(24 * time.Hour),
			),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString([]byte(secret))
}
