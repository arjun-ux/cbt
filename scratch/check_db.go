package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "../database/cbt.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	tables := []string{"users", "teacher_profiles", "student_profiles", "classes", "class_students"}

	for _, tbl := range tables {
		fmt.Printf("--- TABLE: %s ---\n", tbl)
		rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s);", tbl))
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
				fmt.Printf("Scan error: %v\n", err)
				continue
			}
			fmt.Printf("Col #%d: %s %s (notnull=%d, pk=%d, dflt=%v)\n", cid, name, ctype, notnull, pk, dflt.String)
		}
		rows.Close()
	}
}
