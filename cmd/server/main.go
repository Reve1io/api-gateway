package main

import (
	"api-gateway/internal/config"
	"api-gateway/internal/handler"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using environment variables")
	}

	cfg := config.LoadConfig()

	port := cfg.ServerPort

	r := gin.Default()

	h := handler.NewHandler(cfg)

	r.POST("/api/v1/search/part", h.SearchPart)

	r.Run(":" + port)
}
