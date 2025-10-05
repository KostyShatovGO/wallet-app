package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/KostyShatovGO/wallet-app/internal/config"
	dbpkg "github.com/KostyShatovGO/wallet-app/internal/db"
	"github.com/KostyShatovGO/wallet-app/internal/handler"
	"github.com/KostyShatovGO/wallet-app/internal/service"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func connString(cfg *config.Config) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
}

func adminConnString(cfg *config.Config) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, "postgres")
}

func ensureDatabaseExists(cfg *config.Config) error {
	adminDB, err := sql.Open("pgx", adminConnString(cfg))
	if err != nil {
		return fmt.Errorf("open admin connection: %w", err)
	}
	defer adminDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Wait for server to be ready
	for i := 0; i < 10; i++ {
		if err := adminDB.PingContext(ctx); err == nil {
			break
		} else if i == 9 {
			return fmt.Errorf("ping admin db: %w", err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	var exists bool
	if err := adminDB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", cfg.DBName).Scan(&exists); err != nil {
		return fmt.Errorf("check db exists: %w", err)
	}
	if exists {
		return nil
	}
	if _, err := adminDB.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", cfg.DBName)); err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	return nil
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	if err := ensureDatabaseExists(cfg); err != nil {
		log.Fatalf("failed to ensure database exists: %v", err)
	}

	sqlDB, err := sql.Open("pgx", connString(cfg))
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer sqlDB.Close()
	sqlxDB := sqlx.NewDb(sqlDB, "pgx")
	if err := dbpkg.InitDB(sqlxDB); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	log.Println("Migrations applied successfully")

	// Build services and HTTP router
	svc := service.NewService(sqlxDB)
	r := handler.NewRouter(svc)

	// Graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		if err := r.Run(":" + cfg.AppPort); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	<-ctx.Done()
	_ = sqlDB.Close()
}
