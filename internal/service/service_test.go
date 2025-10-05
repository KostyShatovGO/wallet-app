package service

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestGetBalance_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := &walletService{db: sqlxDB}

	walletID := uuid.New()

	mock.ExpectBegin()
	rows := sqlmock.NewRows([]string{"balance"}).AddRow(int64(150))
	mock.ExpectQuery(`SELECT balance FROM wallet WHERE id = \$1`).
		WithArgs(walletID).
		WillReturnRows(rows)
	mock.ExpectCommit()

	bal, err := svc.GetBalance(walletID)
	require.NoError(t, err)
	require.Equal(t, int64(150), bal)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetBalance_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := &walletService{db: sqlxDB}

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT balance FROM wallet WHERE id = \$1`).
		WithArgs(walletID).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, err = svc.GetBalance(walletID)
	require.ErrorIs(t, err, sql.ErrNoRows)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPerformOperation_Deposit(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := &walletService{db: sqlxDB}

	walletID := uuid.New()

	// Begin
	mock.ExpectBegin()
	// SELECT balance FOR UPDATE
	mock.ExpectQuery(`SELECT balance FOR UPDATE FROM wallet WHERE id = \$1`).
		WithArgs(walletID).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(int64(100)))
	// UPDATE new balance = 100 + 50 = 150
	mock.ExpectExec(`UPDATE wallet SET balance = \$1 WHERE id = \$2`).
		WithArgs(int64(150), walletID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// Commit
	mock.ExpectCommit()

	err = svc.PerformOperation(walletID, "DEPOSIT", 50)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPerformOperation_InsufficientFunds(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := &walletService{db: sqlxDB}

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT balance FOR UPDATE FROM wallet WHERE id = \$1`).
		WithArgs(walletID).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(int64(40)))
	mock.ExpectRollback()

	err = svc.PerformOperation(walletID, "WITHDRAW", 50)
	require.Error(t, err)
	require.Contains(t, err.Error(), "insufficient funds")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPerformOperation_Withdraw_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := &walletService{db: sqlxDB}

	walletID := uuid.New()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT balance FOR UPDATE FROM wallet WHERE id = \$1`).
		WithArgs(walletID).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(int64(100)))
	mock.ExpectExec(`UPDATE wallet SET balance = \$1 WHERE id = \$2`).
		WithArgs(int64(50), walletID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = svc.PerformOperation(walletID, "WITHDRAW", 50)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPerformOperation_InvalidOperation(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := &walletService{db: sqlxDB}

	walletID := uuid.New()

	// No DB interactions expected because validation happens before transaction
	err = svc.PerformOperation(walletID, "TRANSFER", 100)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid operation")
	require.NoError(t, mock.ExpectationsWereMet())
}
