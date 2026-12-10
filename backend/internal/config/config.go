package config

import "os"

type Config struct {
	DatabaseURL string
	JWTSecret   string
	UploadDir   string
	APIPort     string
}

func FromEnv() Config {
	return Config{
		DatabaseURL: getenv("DATABASE_URL", "postgres://phd:phd@localhost:5433/phd?sslmode=disable"),
		JWTSecret:   getenv("JWT_SECRET", "dev-secret-change-me"),
		UploadDir:   getenv("UPLOAD_DIR", "./uploads"),
		APIPort:     getenv("API_PORT", "8080"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
