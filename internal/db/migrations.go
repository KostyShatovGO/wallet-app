package db

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func Migrate(db *sql.DB) error {
	if err := goose.Up(db, "./migrations"); err != nil {
		return err
	}
	return nil
}
