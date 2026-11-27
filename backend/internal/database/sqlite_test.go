package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSQLiteDualPoolConcurrency(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "cbt_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test_concurrent.db")
	db, err := NewSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("failed to open dual pool sqlite: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// 1. Create table
	_, err = db.Exec(ctx, `CREATE TABLE test_scores (id INTEGER PRIMARY KEY AUTOINCREMENT, student_name TEXT, score REAL);`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	// 2. Concurrency test: 5 concurrent writers and 20 concurrent readers
	var wg sync.WaitGroup
	errCh := make(chan error, 50)

	// Launch 5 writers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				_, wErr := db.Exec(ctx, `INSERT INTO test_scores (student_name, score) VALUES ($1, $2)`, fmt.Sprintf("student_%d_%d", workerID, j), 85.5)
				if wErr != nil {
					errCh <- fmt.Errorf("writer %d error: %w", workerID, wErr)
					return
				}
			}
		}(i)
	}

	// Launch 20 readers
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				rows, rErr := db.Query(ctx, `SELECT count(*) FROM test_scores`)
				if rErr != nil {
					errCh <- fmt.Errorf("reader %d error: %w", readerID, rErr)
					return
				}
				var count int
				if rows.Next() {
					_ = rows.Scan(&count)
				}
				rows.Close()
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for e := range errCh {
		t.Errorf("concurrency error occurred: %v", e)
	}

	// Verify total inserted
	var total int
	err = db.QueryRow(ctx, `SELECT count(*) FROM test_scores`).Scan(&total)
	if err != nil {
		t.Fatalf("failed to count: %v", err)
	}
	if total != 50 {
		t.Errorf("expected 50 total records, got %d", total)
	}
}
