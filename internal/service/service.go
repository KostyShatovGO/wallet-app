package service

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type WalletService interface {
	PerformOperation(walletID uuid.UUID, opType string, amount int64) error
	GetBalance(walletID uuid.UUID) (int64, error)
}

type walletService struct {
	db *sqlx.DB
}

func (s *walletService) GetBalance(walletID uuid.UUID) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("rollback failed: %v", err)
		}
	}()
	const querySQL = `SELECT balance FROM wallet WHERE id = $1`
	var balance int64
	err = tx.QueryRowContext(ctx, querySQL, walletID).Scan(&balance)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return balance, nil
}

func (s *walletService) PerformOperation(walletID uuid.UUID, opType string, amount int64) error {
	// validate before opening a transaction
	if (opType != "DEPOSIT" && opType != "WITHDRAW") || amount <= 0 {
		return fmt.Errorf("invalid operation")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Printf("rollback failed: %v", err)
		}
	}()
	const querySQL = `SELECT balance FOR UPDATE FROM wallet WHERE id = $1`
	var balance int64
	err = tx.QueryRowContext(ctx, querySQL, walletID).Scan(&balance)
	if err == sql.ErrNoRows {
		return fmt.Errorf("wallet not found")
	}
	if opType == "WITHDRAW" && balance < amount {
		return fmt.Errorf("insufficient funds")
	}
	newBalance := balance
	if opType == "DEPOSIT" {
		newBalance += amount
	} else {
		newBalance -= amount
	}
	_, err = tx.ExecContext(ctx, "UPDATE wallet SET balance = $1 WHERE id = $2", newBalance, walletID)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func NewService(db *sqlx.DB) WalletService {
	return &walletService{db: db}
}
