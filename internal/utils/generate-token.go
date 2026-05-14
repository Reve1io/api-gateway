package utils

import (
	"fmt"
	"pricehub-api-gateway/internal/auth"
	"pricehub-api-gateway/internal/config"
)

func ShowManagerToken(cfg config.Config) {
	token, _ := auth.GenerateToken(
		cfg.JWTSecret,
		"user-1",
		[]string{"manager"},
		[]string{"search.read"},
	)

	fmt.Printf("Token for manager: %v\n", token)
}

func ShowAdminToken(cfg config.Config) {
	token, _ := auth.GenerateToken(
		cfg.JWTSecret,
		"user-1",
		[]string{"admin"},
		[]string{"all"},
	)

	fmt.Printf("Token for Admin: %v\n", token)
}
