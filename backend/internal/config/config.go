package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

type Config struct {
	AppPort              string
	AppSecret            string
	DBDriver             string
	DBPath               string
	DefaultAdminEmail    string
	DefaultAdminPassword string

	// CORSAllowedOrigins berisi origin yang boleh memanggil API dari browser.
	// Kosong berarti hanya same-origin yang diperbolehkan (nginx / Vite proxy).
	CORSAllowedOrigins []string

	// Login serentak: bcrypt cost lebih rendah, verifikasi dibatasi konkurensinya,
	// dan percobaan gagal dibatasi per IP serta per akun.
	BCryptCost             int
	LoginBcryptConcurrency int
	LoginMaxPerIP          int
	LoginMaxPerUser        int
	LoginRateWindow        time.Duration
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
		CORSAllowedOrigins:   parseAllowedOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),

		BCryptCost:             getEnvInt("BCRYPT_COST", 10),
		LoginBcryptConcurrency: getEnvInt("LOGIN_BCRYPT_CONCURRENCY", 4),
		LoginMaxPerIP:          getEnvInt("LOGIN_MAX_PER_IP", 30),
		LoginMaxPerUser:        getEnvInt("LOGIN_MAX_PER_USER", 5),
		LoginRateWindow:        time.Duration(getEnvInt("LOGIN_RATE_WINDOW_SECONDS", 60)) * time.Second,
	}

	return cfg, nil
}

// parseAllowedOrigins memecah daftar origin yang dipisah koma. Origin kosong
// dibuang; hasil kosong berarti tidak ada akses lintas-domain yang diizinkan.
func parseAllowedOrigins(raw string) []string {
	origins := make([]string, 0)
	for _, part := range strings.Split(raw, ",") {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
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

// PasswordCost mengembalikan cost bcrypt yang valid, dengan fallback aman bila
// konfigurasi tidak memuat nilai yang wajar (misalnya pada test).
func (c *Config) PasswordCost() int {
	if c != nil && c.BCryptCost >= bcrypt.MinCost && c.BCryptCost <= bcrypt.MaxCost {
		return c.BCryptCost
	}
	return 10
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	parsed, err := strconv.Atoi(val)
	if err != nil || parsed <= 0 {
		return defaultVal
	}
	return parsed
}
