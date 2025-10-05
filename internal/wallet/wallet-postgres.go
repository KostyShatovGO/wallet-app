package wallet

import (
	"context"
	"fmt"
	"log"
	"time"

	"database/sql"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type PostgresWalletService struct {
	db *sqlx.DB
}

// Create implements WalletService.
func (p *PostgresWalletService) Create(w *Wallet) (Wallet, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	tx, err := p.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Wallet{}, err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("rollback failed: %v", err)
		}
	}()
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	if w.Balance < 0 {
		return Wallet{}, fmt.Errorf("balance cannot be negative")
	}

	const insertSQL = `INSERT INTO wallet(id,balance) VALUES ($1, $2) RETURNING id, balance`
	var out Wallet
	if err := tx.QueryRowContext(ctx, insertSQL, w.ID, w.Balance).Scan(&out.ID, &out.Balance); err != nil {
		return Wallet{}, err
	}

	if err := tx.Commit(); err != nil {
		return Wallet{}, err
	}
	return out, nil
}

// Delete implements WalletService.
func (p *PostgresWalletService) Delete(id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := p.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("rollback failed: %v", err)
		}
	}()

	const deleteSQL = `DELETE FROM wallet WHERE id = $1`

	result, err := tx.ExecContext(ctx, deleteSQL, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("wallet not found")
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// Read implements WalletService.
func (p *PostgresWalletService) Read(id uuid.UUID) (Wallet, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := p.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Wallet{}, err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("rollback failed: %v", err)
		}
	}()

	const readSQL = `
		SELECT id , balance
		FROM wallet 
		WHERE id =$1
	`
	var out Wallet
	if err := tx.QueryRowContext(ctx, readSQL, id).Scan(&out.ID, &out.Balance); err != nil {
		return Wallet{}, err
	}

	if err := tx.Commit(); err != nil {
		return Wallet{}, err
	}

	return out, nil
}

// Update implements WalletService.
func (p *PostgresWalletService) Update(w *Wallet) (Wallet, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := p.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return Wallet{}, err
	}

	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("rollback failed: %v", err)
		}
	}()
	if w.Balance < 0 {
		return Wallet{}, fmt.Errorf("balance cannot be negative")
	}
	const updateSQL = `
		UPDATE wallet
		SET balance = $2
		WHERE id = $1
		RETURNING id, balance
	`
	var out Wallet
	if err := tx.QueryRowContext(ctx, updateSQL, w.ID, w.Balance).Scan(&out.ID, &out.Balance); err != nil {
		return Wallet{}, err
	}

	if err := tx.Commit(); err != nil {
		return Wallet{}, err
	}
	return out, nil
}

func NewWalletServicePostgres(db *sqlx.DB) WalletService {
	return &PostgresWalletService{db: db}
}
