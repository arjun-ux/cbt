package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lms-backend/internal/config"
	"lms-backend/internal/database"
)

func main() {
	fresh := flag.Bool("fresh", false, "Hapus seluruh skema basis data lama dan buat ulang dari awal (Clean & Fresh)")
	clean := flag.Bool("clean", false, "Alias untuk --fresh")
	seedOnly := flag.Bool("seed-only", false, "Hanya jalankan berkas seeder data tanpa migrasi skema")
	cleanUploads := flag.Bool("clean-uploads", true, "Bersihkan seluruh file unggahan sementara di direktori uploads/")
	flag.Parse()

	isFresh := *fresh || *clean

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[FATAL] Gagal memuat konfigurasi: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fmt.Println("=================================================================")
	fmt.Println("         CBT DATABASE SEED & MIGRATION RUNNER (GOLANG)           ")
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

	if cfg.DBDriver == "sqlite" {
		runSQLite(ctx, cfg, dbDir, isFresh, *seedOnly)
	} else {
		log.Fatalf("[FATAL] Driver basis data '%s' tidak didukung untuk skema CBT murni.", cfg.DBDriver)
	}

	fmt.Println("\n=================================================================")
	fmt.Println("  SELESAI: Database CBT berhasil di-seed secara clean & fresh!   ")
	fmt.Println("=================================================================")
}

func runSQLite(ctx context.Context, cfg *config.Config, dbDir string, isFresh bool, seedOnly bool) {
	dbPath := cfg.DBPath
	if isFresh {
		fmt.Printf("\n[PROSES] Membersihkan berkas basis data SQLite lama: %s...\n", dbPath)
		_ = os.Remove(dbPath)
		_ = os.Remove(dbPath + "-wal")
		_ = os.Remove(dbPath + "-shm")
		fmt.Println("[BERHASIL] Berkas SQLite lama berhasil dihapus.")
	}

	db, err := database.NewSQLiteDB(dbPath)
	if err != nil {
		log.Fatalf("[FATAL] Gagal inisialisasi basis data SQLite: %v", err)
	}
	defer db.Close()

	if !seedOnly {
		schemaPath := filepath.Join(dbDir, "schema_cbt_sqlite.sql")
		fmt.Printf("\n[PROSES] Menerapkan skema tabel CBT SQLite dari %s...\n", schemaPath)
		schemaBytes, err := os.ReadFile(schemaPath)
		if err != nil {
			log.Fatalf("[FATAL] Gagal membaca berkas skema SQLite: %v", err)
		}

		if _, err := db.Write.ExecContext(ctx, string(schemaBytes)); err != nil {
			log.Fatalf("[FATAL] Gagal mengeksekusi skema SQLite: %v", err)
		}
		fmt.Println("  -> [BERHASIL] Seluruh tabel skema CBT SQLite aktif.")
	}

	seedPath := filepath.Join(dbDir, "seeds", "001_seed_cbt_sqlite.sql")
	fmt.Printf("\n[PROSES] Mengisi data awal (Seed) CBT SQLite dari %s...\n", seedPath)
	seedBytes, err := os.ReadFile(seedPath)
	if err != nil {
		log.Fatalf("[FATAL] Gagal membaca berkas seeder SQLite: %v", err)
	}

	if _, err := db.Write.ExecContext(ctx, string(seedBytes)); err != nil {
		log.Fatalf("[FATAL] Gagal mengeksekusi seeder SQLite: %v", err)
	}
	fmt.Println("  -> [BERHASIL] Data awal akun Super Admin, Guru, Siswa, Rombel, dan Ruangan terpasang.")
}

func findDatabaseDir() string {
	candidates := []string{
		"database",
		"../database",
		"../../database",
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}

func findUploadsDir(dbDir string) string {
	projectRoot := filepath.Dir(dbDir)
	return filepath.Join(projectRoot, "uploads")
}

func cleanUploadsDir(uploadsDir string) error {
	tmpDirs := []string{
		filepath.Join(uploadsDir, "tmp_import"),
		filepath.Join(uploadsDir, "assignments"),
		filepath.Join(uploadsDir, "lessons"),
	}

	for _, dir := range tmpDirs {
		if _, err := os.Stat(dir); err == nil {
			entries, err := os.ReadDir(dir)
			if err == nil {
				for _, entry := range entries {
					_ = os.RemoveAll(filepath.Join(dir, entry.Name()))
				}
			}
		}
	}
	return nil
}

func getSQLFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	return files, nil
}
