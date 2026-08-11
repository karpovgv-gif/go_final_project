package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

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

const SelectSortedSQL = `SELECT * FROM scheduler ORDER BY date;`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	dataSourceName := fmt.Sprintf("file:%s?busy_timeout=20000&_txlock=immediate", dbFile)

	d, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	d.SetMaxOpenConns(10)
	d.SetConnMaxLifetime(5 * time.Minute)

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
