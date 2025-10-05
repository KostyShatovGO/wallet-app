package wallet

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestPostgresWalletService_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	in := &Wallet{Balance: 100}

	// Expect a transaction begin
	mock.ExpectBegin()

	// Expect INSERT ... RETURNING with any UUID for id and the provided balance
	rows := sqlmock.NewRows([]string{"id", "balance"}).
		AddRow(uuid.New(), in.Balance)

	mock.ExpectQuery(`INSERT INTO wallet\(id,balance\) VALUES \(\$1, \$2\) RETURNING id, balance`).
		WithArgs(sqlmock.AnyArg(), in.Balance).
		WillReturnRows(rows)

	// Expect commit
	mock.ExpectCommit()

	out, err := svc.Create(in)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, out.ID)
	require.Equal(t, int64(100), out.Balance)

	// Ensure all expectations met
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresWalletService_Create_NegativeBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	in := &Wallet{Balance: -10}

	// Транзакция не должна начинаться и запросов к БД быть не должно
	out, err := svc.Create(in)
	require.Error(t, err)
	require.Equal(t, Wallet{}, out)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresWalletService_Read_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	id := uuid.New()

	// Expect a transaction begin
	mock.ExpectBegin()

	// Expect INSERT ... RETURNING with any UUID for id and the provided balance
	rows := sqlmock.NewRows([]string{"id", "balance"}).
		AddRow(id, 100)

	mock.ExpectQuery(`SELECT id, balance FROM wallet WHERE id =$1`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(rows)

	// Expect commit
	mock.ExpectCommit()
	out, err := svc.Read(uuid.New())
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, out.ID)
	require.Equal(t, int64(100), out.Balance)

	require.NoError(t, mock.ExpectationsWereMet())

}

func TestPostgresWalletService_Read_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	id := uuid.New()
	mock.ExpectBegin()

	mock.ExpectQuery(`SELECT id, balance FROM wallet WHERE id = $1`).
		WillReturnError(sql.ErrNoRows)

	// Expect commit
	mock.ExpectRollback()
	out, err := svc.Read(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
	require.Equal(t, Wallet{}, out)

	require.NoError(t, mock.ExpectationsWereMet())
}
func TestPostgresWalletService_Update_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	in := &Wallet{ID: uuid.New(), Balance: 100}

	mock.ExpectBegin()

	rows := sqlmock.NewRows([]string{"id", "balance"}).
		AddRow(in.ID, in.Balance)

	mock.ExpectQuery(`UPDATE wallet SET balance = $2 WHERE id = $1 RETURNING id, balance`).
		WithArgs(in.ID, in.Balance).
		WillReturnRows(rows)

	// Expect commit
	mock.ExpectCommit()

	out, err := svc.Update(in)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, out.ID)
	require.Equal(t, int64(100), out.Balance)

	// Ensure all expectations met
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresWalletService_Update_NegativeBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	in := &Wallet{Balance: -10}

	// Транзакция не должна начинаться и запросов к БД быть не должно
	out, err := svc.Update(in)
	require.Error(t, err)
	require.Equal(t, Wallet{}, out)
	require.ErrorContains(t, err, "balance cannot be negative")
	require.NoError(t, mock.ExpectationsWereMet())

}

func TestPostgresWalletService_Delete_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	mock.ExpectBegin()

	mock.ExpectExec(`DELETE FROM wallet WHERE id = $1`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Expect commit
	mock.ExpectCommit()
	err = svc.Delete(uuid.New())
	require.NoError(t, err)

	require.NoError(t, mock.ExpectationsWereMet())

}

func TestPostgresWalletService_Delete_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	svc := NewWalletServicePostgres(sqlxDB)

	id := uuid.New()
	mock.ExpectBegin()

	mock.ExpectExec(`DELETE FROM wallet WHERE id = $1`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	// Expect commit

	mock.ExpectRollback()
	err = svc.Delete(id)
	require.ErrorContains(t, err, "wallet not found")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestWalletService_CreateAndRead(t *testing.T) {
	db := setupTestDB(t)
	svc := NewWalletServicePostgres(db)
	w := &Wallet{Balance: 100}
	created, err := svc.Create(w)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, created.ID)
	require.Equal(t, int64(100), created.Balance)

	read, err := svc.Read(created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ID, read.ID)
	require.Equal(t, created.Balance, read.Balance)
	defer cleanupDB(db)

}

func TestWalletService_UpdateAndDelete(t *testing.T) {
	db := setupTestDB(t)
	svc := NewWalletServicePostgres(db)
	w := &Wallet{Balance: 100}

	created, err := svc.Create(w)
	require.NoError(t, err)
	w.ID = created.ID

	w.Balance = 200
	updated, err := svc.Update(w)
	require.NoError(t, err)
	require.Equal(t, w.ID, updated.ID)
	require.Equal(t, int64(200), updated.Balance)

	read, err := svc.Read(w.ID)
	require.NoError(t, err)
	require.Equal(t, int64(200), read.Balance)

	err = svc.Delete(w.ID)
	require.NoError(t, err)
	_, err = svc.Read(w.ID)
	require.ErrorIs(t, err, sql.ErrNoRows)
	defer cleanupDB(db)

}
