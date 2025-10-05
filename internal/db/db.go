package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/KostyShatovGO/wallet-app/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
)

func NewDB(cfg *config.Config) (*sqlx.DB, error) {
	if cfg.DBName == "" {
		return nil, fmt.Errorf("DBName is required")
	}
	// Build DSN from config fields
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	stdDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	stdDB.SetMaxOpenConns(100)
	stdDB.SetMaxIdleConns(10)
	stdDB.SetConnMaxLifetime(5 * time.Minute)
	return sqlx.NewDb(stdDB, "pgx"), nil
}

func InitDB(db *sqlx.DB) error {
	return goose.Up(db.DB, "./migrations")
}

func InitDBWithDir(db *sqlx.DB, dir string) error {
	return goose.Up(db.DB, dir)
}
