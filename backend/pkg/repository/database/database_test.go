package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// TestUT23_InitDBMigratesLegacySchema reproduce una base de la primera versión
// (sin columna user_id) y verifica que InitDB la migre sin fallar.
func TestUT23_InitDBMigratesLegacySchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")

	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`
		CREATE TABLE debts (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE incomes (id INTEGER PRIMARY KEY, amount REAL);
		CREATE TABLE payments (id INTEGER PRIMARY KEY, amount REAL, receipt_filename TEXT);`)
	legacy.Close()
	if err != nil {
		t.Fatal(err)
	}

	db, err := InitDB(path)
	if err != nil {
		t.Fatalf("InitDB sobre base antigua: %v", err)
	}
	defer db.Close()

	for _, table := range []string{"debts", "incomes", "payments"} {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name='user_id'", table).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s: falta la columna user_id (n=%d, err=%v)", table, n, err)
		}
	}
}

func TestUT24_InitDBCreatesFolderAndSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nueva", "carpeta", "payvue.db")
	db, err := InitDB(path)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer db.Close()

	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('users','debts','incomes','payments')").Scan(&n)
	if n != 4 {
		t.Errorf("se esperaban 4 tablas, hay %d", n)
	}
}
