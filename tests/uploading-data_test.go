package tests

import (
	"fmt"
	"testing"

	"github.com/joho/godotenv"
)

func TestingUploadingData(t *testing.T) {
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using environment variables")
	}
}
