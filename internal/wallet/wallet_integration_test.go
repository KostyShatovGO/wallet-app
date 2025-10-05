package wallet

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sqlx.DB {
	db, err := sql.Open("pgx", os.Getenv("TEST_DB_URL"))

	require.NoError(t, err)
	require.NoError(t, db.PingContext(context.Background()))

	cleanUpFunc := func() {
		cleanupDB(sqlx.NewDb(db, "pgx"))
		db.Close()
	}
	t.Cleanup(cleanUpFunc)

	return sqlx.NewDb(db, "pgx")

}

func cleanupDB(db *sqlx.DB) error {
	_, err := db.Exec("TRUNCATE TABLE wallet, transactions CASCADE;")
	if err != nil {
		return fmt.Errorf("cleanup failed: %w", err)
	}
	if pingErr := db.PingContext(context.Background()); pingErr != nil {
		return fmt.Errorf("ping db: %w", pingErr)
	}
	return nil
}
func TestDBConnection(t *testing.T) {
	db := setupTestDB(t)
	_, err := db.Exec("SELECT 1")
	require.NoError(t, err)
	defer cleanupDB(db)
}
