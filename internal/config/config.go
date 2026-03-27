package config

import (
	"os"
	"strconv"
)

func GetEnv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func Workers() int {
	n := intFromEnv("WORKERS", 4)
	if n < 1 {
		return 1
	}
	if n > 16 {
		return 16
	}
	return n
}

func SettlementFeeBPS() int {
	n := intFromEnv("SETTLEMENT_FEE_BPS", 250)
	if n < 0 {
		return 0
	}
	if n > 10000 {
		return 10000
	}
	return n
}

func BatchSize() int {
	return intFromEnv("BATCH_SIZE", 10000)
}

func DatabaseURL() string {
	return GetEnv("DATABASE_URL", "postgres://indico:indico@localhost:5433/indico?sslmode=disable")
}

func Port() string {
	return GetEnv("PORT", "8080")
}

func JWTSecret() string {
	return GetEnv("JWT_SECRET", "dev-secret-change-in-production")
}

func intFromEnv(key string, def int) int {
	s := os.Getenv(key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return def
	}
	return n
}
