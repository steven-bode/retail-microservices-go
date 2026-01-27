package security

import (
	"context"
	"errors"
	"time"
)

// Authenticator definiert die Schnittstelle für Authentifizierung
type Authenticator interface {
	// ValidateToken validiert ein JWT Token
	ValidateToken(ctx context.Context, token string) (*Claims, error)

	// GenerateToken generiert ein neues Token (für Testing/Dev)
	GenerateToken(ctx context.Context, subject string, scopes []string, ttl time.Duration) (string, error)
}

type Claims struct {
	Subject   string    // Service Name oder User ID
	Issuer    string    // Token Issuer
	Audience  []string  // Zielgruppe
	ExpiresAt time.Time // Ablaufzeit
	IssuedAt  time.Time // Ausstellungszeit
	Scopes    []string  // Berechtigungen
}

// Validator definiert die Schnittstelle für Input Validation
type Validator interface {
	// Validate validiert ein Struct
	Validate(v interface{}) error

	// ValidateVar validiert einen einzelnen Wert
	ValidateVar(value interface{}, tag string) error
}

// Authorizer definiert die Schnittstelle für Autorisierung
type Authorizer interface {
	// Authorize prüft ob Claims die erforderlichen Scopes haben
	Authorize(claims *Claims, requiredScopes []string) error
}

// Common Errors
var (
	ErrInvalidToken      = errors.New("ungültiges Token")
	ErrExpiredToken      = errors.New("Token abgelaufen")
	ErrInsufficientScope = errors.New("unzureichende Berechtigungen")
	ErrValidationFailed  = errors.New("Validierung fehlgeschlagen")
)

// Context Keys
type authContextKey string

const (
	ClaimsContextKey authContextKey = "claims"
)

// WithClaims fügt Claims zum Context hinzu
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, ClaimsContextKey, claims)
}

func GetClaims(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(ClaimsContextKey).(*Claims)
	return claims, ok
}

// CommonScopes definiert häufig verwendete Scopes
const (
	ScopeReadProducts  = "products:read"
	ScopeWriteProducts = "products:write"
	ScopeReadPrices    = "prices:read"
	ScopeWritePrices   = "prices:write"
	ScopeAdmin         = "admin:*"
)
