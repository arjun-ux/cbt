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

	"golang.org/x/crypto/bcrypt"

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
		fmt.Printf("\n[PROSES] Membersihkan berkas basis data SQLite: %s...\n", dbPath)
		if err := os.Remove(dbPath); err == nil {
			_ = os.Remove(dbPath + "-wal")
			_ = os.Remove(dbPath + "-shm")
			fmt.Println("[BERHASIL] Berkas fisik basis data lama berhasil dihapus.")
		} else {
			fmt.Println("[INFO] Berkas SQLite terkunci oleh proses aktif, pembersihan skema akan dilakukan via transaksi SQL.")
		}
	}

	db, err := database.NewSQLiteDB(dbPath)
	if err != nil {
		log.Fatalf("[FATAL] Gagal inisialisasi basis data SQLite: %v", err)
	}
	defer db.Close()

	if isFresh {
		dropQuery := `
			PRAGMA foreign_keys = OFF;
			DROP TABLE IF EXISTS student_exam_answers;
			DROP TABLE IF EXISTS student_exam_attempts;
			DROP TABLE IF EXISTS exam_schedule_rooms;
			DROP TABLE IF EXISTS exam_schedule_classes;
			DROP TABLE IF EXISTS exam_schedules;
			DROP TABLE IF EXISTS exam_event_allocations;
			DROP TABLE IF EXISTS exam_event_classes;
			DROP TABLE IF EXISTS exam_events;
			DROP TABLE IF EXISTS exam_sessions;
			DROP TABLE IF EXISTS exam_rooms;
			DROP TABLE IF EXISTS questions;
			DROP TABLE IF EXISTS question_banks;
			DROP TABLE IF EXISTS subjects;
			DROP TABLE IF EXISTS class_students;
			DROP TABLE IF EXISTS classes;
			DROP TABLE IF EXISTS semesters;
			DROP TABLE IF EXISTS academic_years;
			DROP TABLE IF EXISTS student_profiles;
			DROP TABLE IF EXISTS teacher_profiles;
			DROP TABLE IF EXISTS user_roles;
			DROP TABLE IF EXISTS roles;
			DROP TABLE IF EXISTS users;
			DROP TABLE IF EXISTS system_settings;
			PRAGMA foreign_keys = ON;
		`
		if _, err := db.Write.ExecContext(ctx, dropQuery); err != nil {
			log.Fatalf("[FATAL] Gagal membersihkan tabel lama: %v", err)
		}
		fmt.Println("[BERHASIL] Seluruh tabel lama berhasil dibersihkan (Clean Slate).")
	}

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
	fmt.Println("  -> [BERHASIL] Data awal Master Data, Rombel, Mapel, dan Ruangan terpasang.")

	// Sinkronisasi Kredensial Super Admin dari .env (Password dinamis di-hash secara real-time)
	adminEmail := cfg.DefaultAdminEmail
	adminPassword := cfg.DefaultAdminPassword
	if adminEmail != "" && adminPassword != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), 12)
		if err != nil {
			log.Printf("[WARNING] Gagal membuat hash password admin dari .env: %v", err)
		} else {
			syncAdminQuery := `
				INSERT INTO users (id, username, email, password_hash, full_name, phone, status, email_verified_at)
				VALUES ('10000000-0000-0000-0000-000000000001', 'superadmin', $1, $2, 'Super Administrator', '082336659202', 'active', datetime('now'))
				ON CONFLICT (id) DO UPDATE SET
					email = excluded.email,
					password_hash = excluded.password_hash;

				INSERT OR IGNORE INTO user_roles (user_id, role_id)
				VALUES ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001');
			`
			if _, err := db.Write.ExecContext(ctx, syncAdminQuery, adminEmail, string(hash)); err != nil {
				log.Printf("[WARNING] Gagal sinkronisasi akun admin dari .env: %v", err)
			} else {
				fmt.Printf("  -> [BERHASIL] Akun Super Admin disinkronisasi dari .env: %s (Password dari DEFAULT_ADMIN_PASSWORD)\n", adminEmail)
			}
		}
	}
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
