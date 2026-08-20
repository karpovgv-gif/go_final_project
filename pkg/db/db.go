package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(256) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    repeat VARCHAR(128) NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// Создаём БД
func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	dataSourceName := fmt.Sprintf("file:%s?busy_timeout=5000&_txlock=immediate", dbFile)

	d, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	d.SetMaxOpenConns(10)
	d.SetConnMaxLifetime(0)

	if install {
		_, err = d.Exec(schema)
		if err != nil {
			d.Close()
			return fmt.Errorf("create schema: %w", err)
		}
	}

	db = d
	return nil
}

func GetDB() *sql.DB {
	return db
}

func Close() error {
	if db == nil {
		return nil
	}

	err := db.Close()
	db = nil
	return err
}
