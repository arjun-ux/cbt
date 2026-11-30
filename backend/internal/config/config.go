package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort              string
	AppSecret            string
	DBDriver             string
	DBPath               string
	DefaultAdminEmail    string
	DefaultAdminPassword string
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

	appSecret := os.Getenv("APP_SECRET")
	if appSecret == "" {
		return nil, fmt.Errorf("APP_SECRET wajib disetel di berkas .env atau variabel lingkungan")
	}

	rawDBPath := getEnv("DB_PATH", "database/cbt.db")
	resolvedDBPath := resolveProjectRelativePath(rawDBPath)

	cfg := &Config{
		AppPort:              getEnv("APP_PORT", "8080"),
		AppSecret:            appSecret,
		DBDriver:             getEnv("DB_DRIVER", "sqlite"),
		DBPath:               resolvedDBPath,
		DefaultAdminEmail:    getEnv("DEFAULT_ADMIN_EMAIL", "admin@cbt.sch.id"),
		DefaultAdminPassword: getEnv("DEFAULT_ADMIN_PASSWORD", "Admin123!"),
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
	return c.DBPath
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
