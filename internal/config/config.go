package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort  string
	DynamicURL  string
	Pricelists  string
	RedisServer string
}

func LoadConfig() Config {
	cfg := Config{
		ServerPort:  getEnv("PORT", "5006"),
		DynamicURL:  getEnv("DYNAMIC_RU", ""),
		Pricelists:  getEnv("PRICELISTS_DB", ""),
		RedisServer: getEnv("REDIS_SERVER", "127.0.0.1:6379"),
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func GetEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
