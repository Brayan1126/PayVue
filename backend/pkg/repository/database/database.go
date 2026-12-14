package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // driver SQLite escrito en Go puro (no requiere gcc)
)

// InitDB abre (o crea) la base de datos SQLite y garantiza el esquema.
func InitDB(dbPath string) (*sql.DB, error) {
	if dir := filepath.Dir(dbPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("error creating database folder: %w", err)
		}
	}

	// foreign_keys: activa ON DELETE CASCADE; busy_timeout: evita "database is locked".
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", filepath.ToSlash(dbPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}
	// SQLite admite un solo escritor a la vez.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("error creating tables: %w", err)
	}

	// La migración va antes de los índices: las bases de la primera versión
	// no tienen la columna user_id que los índices necesitan.
	if err := migrateUserID(db); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	if err := createIndexes(db); err != nil {
		return nil, fmt.Errorf("error creating indexes: %w", err)
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS debts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL DEFAULT 0,
		name TEXT NOT NULL,
		total_amount REAL NOT NULL,
		remaining_amount REAL NOT NULL,
		due_date DATETIME NOT NULL,
		interest_rate REAL NOT NULL,
		num_installments INTEGER NOT NULL,
		installment_amount REAL NOT NULL,
		payment_day INTEGER NOT NULL,
		paid BOOLEAN DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS incomes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL DEFAULT 0,
		amount REAL NOT NULL,
		source TEXT NOT NULL,
		date DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS payments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL DEFAULT 0,
		amount REAL NOT NULL,
		debt_id INTEGER NOT NULL,
		receipt_filename TEXT,
		date DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		FOREIGN KEY (debt_id) REFERENCES debts(id) ON DELETE CASCADE
	);
	`

	_, err := db.Exec(schema)
	return err
}

func createIndexes(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE INDEX IF NOT EXISTS idx_debts_user_id ON debts(user_id);
	CREATE INDEX IF NOT EXISTS idx_incomes_user_id ON incomes(user_id);
	CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id);
	CREATE INDEX IF NOT EXISTS idx_payments_receipt ON payments(receipt_filename);
	`)
	return err
}

// migrateUserID añade la columna user_id a bases creadas con la primera versión.
func migrateUserID(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('debts') WHERE name='user_id'").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	migrations := []string{
		"ALTER TABLE debts ADD COLUMN user_id INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE incomes ADD COLUMN user_id INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE payments ADD COLUMN user_id INTEGER NOT NULL DEFAULT 0",
	}
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			log.Printf("Migration step skipped (may already exist): %v", err)
		}
	}
	return nil
}
