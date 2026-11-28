package config

import "os"

type Config struct {
	Port          string
	DatabaseURL   string
	MigrationsDir string
}

// Load membaca env var; jika kosong dipakai default untuk development lokal.
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   getenv("DATABASE_URL", "postgres://stockflow:stockflow_dev@localhost:5434/stockflow?sslmode=disable"),
		MigrationsDir: getenv("MIGRATIONS_DIR", "migrations"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}