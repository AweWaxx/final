package db

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX idx_scheduler_date ON scheduler(date);
`

func Init(dbFile string) error {
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	install := false
	if _, err := os.Stat(dbFile); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			install = true
		} else {
			return err
		}
	}

	if dir := filepath.Dir(dbFile); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	d, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if err := d.Ping(); err != nil {
		_ = d.Close()
		return err
	}

	if install {
		if _, err := d.Exec(schema); err != nil {
			_ = d.Close()
			return err
		}
	}

	DB = d
	return nil
}

func Close() error {
	if DB == nil {
		return nil
	}
	return DB.Close()
}
