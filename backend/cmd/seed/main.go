package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"lms-backend/internal/config"
	"lms-backend/internal/database"
)

func main() {
	fresh := flag.Bool("fresh", false, "Hapus seluruh skema tabel lama dan buat ulang dari awal (Clean & Fresh)")
	clean := flag.Bool("clean", false, "Alias untuk --fresh")
	seedOnly := flag.Bool("seed-only", false, "Hanya jalankan berkas seeder data tanpa migrasi")
	cleanUploads := flag.Bool("clean-uploads", true, "Bersihkan seluruh file unggahan di direktori uploads/")
	flag.Parse()

	isFresh := *fresh || *clean

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[FATAL] Gagal memuat konfigurasi: %v", err)
	}

	db, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("[FATAL] Gagal koneksi database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Println("=================================================================")
	fmt.Println("         LMS DATABASE SEED & MIGRATION RUNNER (GOLANG)           ")
	fmt.Println("=================================================================")

	dbDir := findDatabaseDir()
	if dbDir == "" {
		log.Fatalf("[FATAL] Direktori database/ tidak ditemukan")
	}

	uploadsDir := findUploadsDir(dbDir)
	if *cleanUploads {
		if err := cleanUploadsDir(uploadsDir); err != nil {
			log.Printf("[WARNING] Gagal membersihkan direktori uploads: %v", err)
		}
	}

	if isFresh {
		fmt.Println("\n[PROSES] Membersihkan seluruh database (DROP & RECREATE SCHEMA public)...")
		dropSQL := `
			DROP SCHEMA IF EXISTS public CASCADE;
			CREATE SCHEMA public;
			GRANT ALL ON SCHEMA public TO postgres;
			GRANT ALL ON SCHEMA public TO public;
			CREATE EXTENSION IF NOT EXISTS "pgcrypto";
		`
		if _, err := db.Pool.Exec(ctx, dropSQL); err != nil {
			log.Fatalf("[FATAL] Gagal me-reset schema database: %v", err)
		}
		fmt.Println("[BERHASIL] Skema database berhasil di-reset bersih (Clean slate).")
	}

	// Buat tabel pencatat migrasi
	_, err = db.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			filename VARCHAR(255) NOT NULL UNIQUE,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		log.Fatalf("[FATAL] Gagal membuat tabel schema_migrations: %v", err)
	}

	// Jalankan berkas migrasi berurutan
	if !*seedOnly {
		migrationsDir := filepath.Join(dbDir, "migrations")
		migrationFiles, err := getSQLFiles(migrationsDir)
		if err != nil {
			log.Fatalf("[FATAL] Gagal membaca berkas migrasi: %v", err)
		}

		fmt.Println("\n[PROSES] Menjalankan berkas migrasi skema tabel...")
		for _, file := range migrationFiles {
			fname := filepath.Base(file)

			var exists bool
			_ = db.Pool.QueryRow(ctx, "SELECT true FROM schema_migrations WHERE filename = $1;", fname).Scan(&exists)
			if exists && !isFresh {
				fmt.Printf("  - [LEWAT] %s (sudah diterapkan)\n", fname)
				continue
			}

			fmt.Printf("  - [EKSEKUSI] %s... ", fname)
			content, err := os.ReadFile(file)
			if err != nil {
				log.Fatalf("\n[FATAL] Gagal membaca %s: %v", fname, err)
			}

			if _, err := db.Pool.Exec(ctx, string(content)); err != nil {
				log.Fatalf("\n[FATAL] Gagal mengeksekusi %s: %v", fname, err)
			}

			_, _ = db.Pool.Exec(ctx, "INSERT INTO schema_migrations (filename) VALUES ($1) ON CONFLICT DO NOTHING;", fname)
			fmt.Println("OK")
		}
	}

	// Jalankan berkas seeder
	seedsDir := filepath.Join(dbDir, "seeds")
	seedFiles, err := getSQLFiles(seedsDir)
	if err != nil {
		log.Fatalf("[FATAL] Gagal membaca berkas seeder: %v", err)
	}

	fmt.Println("\n[PROSES] Menjalankan pengisian data awal (Seeds)...")
	for _, file := range seedFiles {
		fname := filepath.Base(file)
		fmt.Printf("  - [SEED] %s... ", fname)
		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("\n[FATAL] Gagal membaca %s: %v", fname, err)
		}

		if _, err := db.Pool.Exec(ctx, string(content)); err != nil {
			log.Fatalf("\n[FATAL] Gagal mengeksekusi seeder %s: %v", fname, err)
		}
		fmt.Println("OK")
	}

	fmt.Println("\n=================================================================")
	fmt.Println("  SELESAI: Database berhasil di-seed secara clean & fresh!       ")
	fmt.Println("=================================================================")
}

func findDatabaseDir() string {
	candidates := []string{
		"database",
		"../database",
		"../../database",
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	return ""
}

func findUploadsDir(dbDir string) string {
	if dbDir != "" {
		rootDir := filepath.Dir(dbDir)
		candidate := filepath.Join(rootDir, "uploads")
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return candidate
		}
	}
	candidates := []string{
		"uploads",
		"../uploads",
		"../../uploads",
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	if dbDir != "" {
		return filepath.Join(filepath.Dir(dbDir), "uploads")
	}
	return "uploads"
}

func cleanUploadsDir(uploadsDir string) error {
	if uploadsDir == "" {
		return fmt.Errorf("direktori uploads tidak ditemukan")
	}

	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori uploads: %w", err)
	}

	fmt.Printf("\n[PROSES] Membersihkan berkas di direktori unggahan (%s)...\n", uploadsDir)
	deletedCount := 0

	entries, err := os.ReadDir(uploadsDir)
	if err != nil {
		return fmt.Errorf("gagal membaca direktori uploads: %w", err)
	}

	for _, entry := range entries {
		itemPath := filepath.Join(uploadsDir, entry.Name())
		if entry.IsDir() {
			_ = filepath.Walk(itemPath, func(path string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					deletedCount++
				}
				return nil
			})
			if err := os.RemoveAll(itemPath); err != nil {
				log.Printf("  [WARNING] Gagal membersihkan folder %s: %v", itemPath, err)
			}
		} else {
			deletedCount++
			if err := os.Remove(itemPath); err != nil {
				log.Printf("  [WARNING] Gagal menghapus berkas %s: %v", itemPath, err)
			}
		}
	}

	subDirs := []string{"lessons", "questions", "audio", "assignments"}
	for _, sub := range subDirs {
		target := filepath.Join(uploadsDir, sub)
		if err := os.MkdirAll(target, 0755); err != nil {
			log.Printf("  [WARNING] Gagal meregenerasi direktori %s: %v", target, err)
		}
	}

	fmt.Printf("[BERHASIL] Direktori unggahan dibersihkan (%d berkas dihapus). Struktur subfolder standar diregenerasi.\n", deletedCount)
	return nil
}

func getSQLFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}
