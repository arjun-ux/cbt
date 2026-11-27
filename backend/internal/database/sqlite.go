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

var ErrNoRows = sql.ErrNoRows

// CommandTag merepresentasikan hasil eksekusi SQL (kompatibel dengan pola pgconn.CommandTag / sql.Result)
type CommandTag struct {
	rowsAffected int64
	lastInsertID int64
}

func (c CommandTag) RowsAffected() int64 {
	return c.rowsAffected
}

func (c CommandTag) LastInsertId() (int64, error) {
	return c.lastInsertID, nil
}

// Tx membungkus *sql.Tx agar kompatibel dengan pemanggilan query bertransaksi
type Tx struct {
	tx *sql.Tx
}

func (t *Tx) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, query, args...)
}

func (t *Tx) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(ctx, query, args...)
}

func (t *Tx) Exec(ctx context.Context, query string, args ...any) (CommandTag, error) {
	res, err := t.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return CommandTag{}, err
	}
	ra, _ := res.RowsAffected()
	lid, _ := res.LastInsertId()
	return CommandTag{rowsAffected: ra, lastInsertID: lid}, nil
}

func (t *Tx) Commit(ctx ...context.Context) error {
	return t.tx.Commit()
}

func (t *Tx) Rollback(ctx ...context.Context) error {
	return t.tx.Rollback()
}

type DB struct {
	Read  *sql.DB
	Write *sql.DB
	Pool  *DBPool
}

type DBPool struct {
	Read  *sql.DB
	Write *sql.DB
}

func (p *DBPool) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return p.Read.QueryContext(ctx, query, args...)
}

func (p *DBPool) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return p.Read.QueryRowContext(ctx, query, args...)
}

func (p *DBPool) Exec(ctx context.Context, query string, args ...any) (CommandTag, error) {
	res, err := p.Write.ExecContext(ctx, query, args...)
	if err != nil {
		return CommandTag{}, err
	}
	ra, _ := res.RowsAffected()
	lid, _ := res.LastInsertId()
	return CommandTag{rowsAffected: ra, lastInsertID: lid}, nil
}

func (p *DBPool) Begin(ctx context.Context) (*Tx, error) {
	tx, err := p.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &Tx{tx: tx}, nil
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

	pool := &DBPool{Read: dbRead, Write: dbWrite}
	log.Printf("[DATABASE] SQLite aktif di %s (Mode WAL, Dual-Pool Concurrency)", dbPath)
	return &DB{Read: dbRead, Write: dbWrite, Pool: pool}, nil
}

func (db *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return db.Read.QueryContext(ctx, query, args...)
}

func (db *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return db.Read.QueryRowContext(ctx, query, args...)
}

func (db *DB) Exec(ctx context.Context, query string, args ...any) (CommandTag, error) {
	return db.Pool.Exec(ctx, query, args...)
}

func (db *DB) Begin(ctx context.Context) (*Tx, error) {
	return db.Pool.Begin(ctx)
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
