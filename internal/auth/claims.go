package auth

import "github.com/golang-jwt/jwt/v5"

type Claims struct {
	Sub         string   `json:"sub"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	Tenant      string   `json:"tenant"`

	jwt.RegisteredClaims
}
