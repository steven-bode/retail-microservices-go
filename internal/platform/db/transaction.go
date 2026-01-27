package db

import (
	"context"
	"errors"
)

type Transaction interface {
	// Commit committed die Transaktion
	Commit(ctx context.Context) error

	// Rollback rollt die Transaktion zurück
	Rollback(ctx context.Context) error

	// Exec führt eine Query ohne Rückgabewert aus
	Exec(ctx context.Context, query string, args ...interface{}) error

	// Query führt eine Query mit Rückgabewerten aus
	Query(ctx context.Context, query string, args ...interface{}) (Rows, error)

	// QueryRow führt eine Query aus die genau eine Zeile zurückgibt
	QueryRow(ctx context.Context, query string, args ...interface{}) Row
}

// TransactionManager verwaltet Datenbank-Transaktionen
type TransactionManager interface {
	// BeginTx startet eine neue Transaktion
	BeginTx(ctx context.Context) (Transaction, error)
	WithTransaction(ctx context.Context, fn func(ctx context.Context, tx Transaction) error) error
}

type Rows interface {
	// Next bewegt den Cursor zur nächsten Zeile
	Next() bool

	// Scan liest die aktuelle Zeile in die übergebenen Variablen
	Scan(dest ...interface{}) error

	// Close schließt die Rows
	Close() error

	// Err gibt den letzten Fehler zurück
	Err() error
}

type Row interface {
	// Scan liest die Zeile in die übergebenen Variablen
	Scan(dest ...interface{}) error
}

// Common Errors
var (
	ErrNoRows              = errors.New("keine Zeilen gefunden")
	ErrDuplicateKey        = errors.New("Duplikat-Schlüssel Verletzung")
	ErrForeignKeyViolation = errors.New("Fremdschlüssel-Verletzung")
	ErrConnectionFailed    = errors.New("Datenbankverbindung fehlgeschlagen")
)
