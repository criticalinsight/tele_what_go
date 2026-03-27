package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

func main() {
	dbFile := "tele_what.db"
	if len(os.Args) > 1 {
		dbFile = os.Args[1]
	}

	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		log.Fatalf("Database file %s not found", dbFile)
	}

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// 1. Find all whatsmeow tables
	rows, err := db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name LIKE 'whatsmeow_%'")
	if err != nil {
		log.Fatalf("Failed to query tables: %v", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			log.Fatal(err)
		}
		tables = append(tables, name)
	}

	if len(tables) == 0 {
		fmt.Println("No WhatsApp session tables found. Session might already be clear.")
		return
	}

	fmt.Printf("Found %d session tables. Purging...\n", len(tables))

	// 2. Drop or Truncate tables
	// To be safe and simple, we'll just drop them. whatsmeow will recreate them on next start.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	for _, table := range tables {
		fmt.Printf(" - Dropping %s\n", table)
		_, err := tx.ExecContext(ctx, fmt.Sprintf("DROP TABLE %s", table))
		if err != nil {
			tx.Rollback()
			log.Fatalf("Failed to drop %s: %v", table, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("Failed to commit transaction: %v", err)
	}

	fmt.Println("✅ WhatsApp session cleared successfully.")
	fmt.Println("Next time you start the bridge, it will prompt for a new QR code.")
}
