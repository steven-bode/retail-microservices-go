package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/platform/db"
)

// TransactionManager implementiert db.TransactionManager für PostgreSQL
type TransactionManager struct {
	pool *pgxpool.Pool
}

func NewTransactionManager(pool *pgxpool.Pool) *TransactionManager {
	return &TransactionManager{pool: pool}
}

// BeginTx startet eine neue Transaktion
func (tm *TransactionManager) BeginTx(ctx context.Context) (db.Transaction, error) {
	pgxTx, err := tm.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	return &transaction{tx: pgxTx}, nil
}

// WithTransaction führt eine Funktion innerhalb einer Transaktion aus
func (tm *TransactionManager) WithTransaction(ctx context.Context, fn func(ctx context.Context, tx db.Transaction) error) error {
	tx, err := tm.BeginTx(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if err := tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
			_ = err
		}
	}()

	// Execute function
	if err := fn(ctx, tx); err != nil {
		return err
	}

	// Commit
	return tx.Commit(ctx)
}

// transaction ist die PostgreSQL-Implementierung von db.Transaction
type transaction struct {
	tx pgx.Tx
}

func (t *transaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *transaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

func (t *transaction) Exec(ctx context.Context, query string, args ...interface{}) error {
	_, err := t.tx.Exec(ctx, query, args...)
	return err
}

func (t *transaction) Query(ctx context.Context, query string, args ...interface{}) (db.Rows, error) {
	rows, err := t.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &rowsAdapter{rows: rows}, nil
}

func (t *transaction) QueryRow(ctx context.Context, query string, args ...interface{}) db.Row {
	return &rowAdapter{row: t.tx.QueryRow(ctx, query, args...)}
}

// rowsAdapter adaptiert pgx.Rows auf db.Rows
type rowsAdapter struct {
	rows pgx.Rows
}

func (r *rowsAdapter) Next() bool {
	return r.rows.Next()
}

func (r *rowsAdapter) Scan(dest ...interface{}) error {
	return r.rows.Scan(dest...)
}

func (r *rowsAdapter) Close() error {
	r.rows.Close()
	return nil
}

func (r *rowsAdapter) Err() error {
	return r.rows.Err()
}

// rowAdapter adaptiert pgx.Row auf db.Row
type rowAdapter struct {
	row pgx.Row
}

func (r *rowAdapter) Scan(dest ...interface{}) error {
	return r.row.Scan(dest...)
}
