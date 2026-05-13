package utils

import (
	"api-gateway/internal/auth"
	"api-gateway/internal/config"
	"fmt"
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
