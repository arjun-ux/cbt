package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	Read  *sql.DB
	Write *sql.DB
}

// NewSQLiteDB menginisialisasi koneksi SQLite berbasis Dual-Pool (WAL Mode)
// Pool Baca (Read): Mendukung 50 koneksi simultan tanpa memblokir
// Pool Tulis (Write): Tepat 1 koneksi untuk mengantrekan write dalam memori tanpa konflik disk (anti SQLITE_BUSY)
func NewSQLiteDB(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("gagal membuat direktori database sqlite: %w", err)
		}
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)&_pragma=temp_store(MEMORY)&_pragma=cache_size(-64000)", dbPath)

	// Inisialisasi Pool Baca
	dbRead, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka sqlite read pool: %w", err)
	}
	dbRead.SetMaxOpenConns(50)
	dbRead.SetMaxIdleConns(10)
	dbRead.SetConnMaxLifetime(1 * time.Hour)

	// Inisialisasi Pool Tulis (Single-Writer Queue di Go runtime)
	dbWrite, err := sql.Open("sqlite", dsn)
	if err != nil {
		_ = dbRead.Close()
		return nil, fmt.Errorf("gagal membuka sqlite write pool: %w", err)
	}
	dbWrite.SetMaxOpenConns(1)
	dbWrite.SetMaxIdleConns(1)
	dbWrite.SetConnMaxLifetime(1 * time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := dbRead.PingContext(ctx); err != nil {
		_ = dbRead.Close()
		_ = dbWrite.Close()
		return nil, fmt.Errorf("gagal ping sqlite: %w", err)
	}

	log.Printf("[DATABASE] SQLite aktif di %s (Mode WAL, Dual-Pool Concurrency)", dbPath)
	return &DB{Read: dbRead, Write: dbWrite}, nil
}

func (db *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return db.Read.QueryContext(ctx, query, args...)
}

func (db *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return db.Read.QueryRowContext(ctx, query, args...)
}

func (db *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return db.Write.ExecContext(ctx, query, args...)
}

func (db *DB) Begin(ctx context.Context) (*sql.Tx, error) {
	return db.Write.BeginTx(ctx, nil)
}

func (db *DB) Close() {
	if db.Read != nil {
		_ = db.Read.Close()
	}
	if db.Write != nil {
		_ = db.Write.Close()
	}
	log.Println("[DATABASE] Koneksi SQLite ditutup.")
}
