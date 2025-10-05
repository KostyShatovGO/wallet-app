package db_test

import (
	"testing"

	"github.com/KostyShatovGO/wallet-app/internal/config"
	dbpkg "github.com/KostyShatovGO/wallet-app/internal/db"
	"github.com/stretchr/testify/require"
)

func TestNewDB(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "1357924680q",
		DBName:     "mydb",
	}
	sqlxDB, err := dbpkg.NewDB(cfg)
	require.NoError(t, err)
	require.NotNil(t, sqlxDB)

	require.Equal(t, 100, sqlxDB.DB.Stats().MaxOpenConnections)

	defer sqlxDB.Close()
}

func TestInitDB(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "1357924680q",
		DBName:     "mydb",
	}

	sqlxDB, err := dbpkg.NewDB(cfg)
	require.NoError(t, err)
	defer sqlxDB.Close()

	err = dbpkg.InitDB(sqlxDB)
	require.NoError(t, err)

	// Quick probe that a known table exists after migrations
	_, err = sqlxDB.Query("SELECT 1 FROM wallet LIMIT 1")
	require.NoError(t, err)
}

func TestNewDB_InvalidConfig(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "1357924680q",
		DBName:     "",
	}
	_, err := dbpkg.NewDB(cfg)
	require.Error(t, err)
}

func TestInitDB_FailingMigration(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "1357924680q",
		DBName:     "mydb",
	}

	sqlxDB, err := dbpkg.NewDB(cfg)
	require.NoError(t, err)
	defer sqlxDB.Close()

	// Point to a non-existent directory to force goose error
	err = dbpkg.InitDBWithDir(sqlxDB, "./migrations-does-not-exist")
	require.Error(t, err)
}
