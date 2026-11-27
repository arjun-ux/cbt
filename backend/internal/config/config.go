package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv         string
	AppPort        string
	AppSecret      string
	DBDriver       string
	DBPath         string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	DBSSLMode      string
	StorageDriver  string
	StoragePath    string
}

func LoadConfig() (*Config, error) {
	// Coba cari berkas .env di direktori saat ini, parent direktori, atau direktori executable
	envPaths := []string{
		".env",
		"../.env",
		filepath.Join("..", "..", ".env"),
	}

	if execPath, err := os.Executable(); err == nil {
		execDir := filepath.Dir(execPath)
		envPaths = append(envPaths,
			filepath.Join(execDir, ".env"),
			filepath.Join(execDir, "..", ".env"),
			filepath.Join(execDir, "..", "..", ".env"),
		)
	}

	for _, p := range envPaths {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			break
		}
	}

	rawDBPath := getEnv("DB_PATH", "database/cbt.db")
	resolvedDBPath := resolveProjectRelativePath(rawDBPath)

	cfg := &Config{
		AppEnv:        getEnv("APP_ENV", "development"),
		AppPort:       getEnv("APP_PORT", "8080"),
		AppSecret:     getEnv("APP_SECRET", "default_secret_lms_super_secure_key_2026"),
		DBDriver:      getEnv("DB_DRIVER", "sqlite"),
		DBPath:        resolvedDBPath,
		DBHost:        getEnv("DB_HOST", "127.0.0.1"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBName:        getEnv("DB_NAME", "cbt_db"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "postgres"),
		DBSSLMode:     getEnv("DB_SSLMODE", "disable"),
		StorageDriver: getEnv("STORAGE_DRIVER", "local"),
		StoragePath:   getEnv("STORAGE_LOCAL_PATH", "./uploads"),
	}

	return cfg, nil
}

func resolveProjectRelativePath(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	// Jika direktori database/ ada di folder saat ini
	if info, err := os.Stat("database"); err == nil && info.IsDir() {
		abs, _ := filepath.Abs(rel)
		return abs
	}
	// Jika direktori database/ ada di parent folder (misal dijalankan dari backend/)
	if info, err := os.Stat(filepath.Join("..", "database")); err == nil && info.IsDir() {
		abs, _ := filepath.Abs(filepath.Join("..", rel))
		return abs
	}
	abs, _ := filepath.Abs(rel)
	return abs
}

func (c *Config) GetDSN() string {
	if c.DBDriver == "sqlite" {
		return c.DBPath
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
