package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type PriceQuote struct {
	ProductID       uuid.UUID
	SKU             string
	BasePrice       Money
	DiscountedPrice Money
	Discount        Discount
	CustomerTier    CustomerTier
	ValidUntil      time.Time
	CalculatedAt    time.Time
}

type Money struct {
	Amount   int64
	Currency string
}

type Discount struct {
	Type       DiscountType
	Value      int64  // Percentage (100 = 1%) oder Absolute Amount in Cents
	ReasonCode string // Z.B. "TIER_GOLD", "PROMO_SUMMER2026"
}

// DiscountType definiert die Art des Rabatts
type DiscountType string

const (
	DiscountTypeNone       DiscountType = "none"
	DiscountTypePercentage DiscountType = "percentage"
	DiscountTypeAbsolute   DiscountType = "absolute"
)

type CustomerTier string

const (
	CustomerTierStandard CustomerTier = "standard"
	CustomerTierSilver   CustomerTier = "silver"
	CustomerTierGold     CustomerTier = "gold"
	CustomerTierPlatinum CustomerTier = "platinum"
)

// PriceRule definiert eine Preisregel
type PriceRule struct {
	ID            uuid.UUID
	Name          string
	Description   string
	Priority      int // Höhere Priorität wird zuerst angewandt
	CustomerTier  CustomerTier
	DiscountType  DiscountType
	DiscountValue int64
	ValidFrom     time.Time
	ValidUntil    time.Time
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ProductSnapshot ist das Read Model für Produktdaten im Pricing Service
// Wird durch Events aus catalog-service synchronisiert
type ProductSnapshot struct {
	ProductID   uuid.UUID
	SKU         string
	Name        string
	Category    string
	BasePrice   Money
	InStock     bool
	LastUpdated time.Time
}

// Validation Errors
var (
	ErrInvalidAmount       = errors.New("Betrag darf nicht negativ sein")
	ErrInvalidCurrency     = errors.New("ungültige Währung")
	ErrInvalidTier         = errors.New("ungültige Kundenkategorie")
	ErrProductNotAvailable = errors.New("Produkt nicht verfügbar")
	ErrNoPriceFound        = errors.New("kein Preis gefunden")
	ErrInvalidDiscount     = errors.New("ungültiger Rabatt")
)

func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, ErrInvalidAmount
	}
	if !isValidCurrency(currency) {
		return Money{}, ErrInvalidCurrency
	}
	return Money{Amount: amount, Currency: currency}, nil
}

// Add addiert zwei Money Werte (gleiche Währung)
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, errors.New("kann nur Beträge gleicher Währung addieren")
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

// Subtract subtrahiert zwei Money Werte
func (m Money) Subtract(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, errors.New("kann nur Beträge gleicher Währung subtrahieren")
	}
	if m.Amount < other.Amount {
		return Money{}, ErrInvalidAmount
	}
	return Money{Amount: m.Amount - other.Amount, Currency: m.Currency}, nil
}

// ApplyDiscount wendet einen Rabatt an
func (m Money) ApplyDiscount(discount Discount) (Money, error) {
	switch discount.Type {
	case DiscountTypeNone:
		return m, nil

	case DiscountTypePercentage:
		// discount.Value ist in basis points (100 = 1%)
		if discount.Value < 0 || discount.Value > 10000 { // Max 100%
			return Money{}, ErrInvalidDiscount
		}
		discountAmount := (m.Amount * discount.Value) / 10000
		return Money{Amount: m.Amount - discountAmount, Currency: m.Currency}, nil

	case DiscountTypeAbsolute:
		if discount.Value > m.Amount {
			// Preis kann nicht negativ werden
			return Money{Amount: 0, Currency: m.Currency}, nil
		}
		return Money{Amount: m.Amount - discount.Value, Currency: m.Currency}, nil

	default:
		return Money{}, ErrInvalidDiscount
	}
}

func NewPriceRule(name, description string, tier CustomerTier, discountType DiscountType, discountValue int64, validFrom, validUntil time.Time) (*PriceRule, error) {
	if name == "" {
		return nil, errors.New("Regelname darf nicht leer sein")
	}
	if !isValidTier(tier) {
		return nil, ErrInvalidTier
	}
	if discountValue < 0 {
		return nil, ErrInvalidDiscount
	}

	return &PriceRule{
		ID:            uuid.New(),
		Name:          name,
		Description:   description,
		Priority:      0,
		CustomerTier:  tier,
		DiscountType:  discountType,
		DiscountValue: discountValue,
		ValidFrom:     validFrom,
		ValidUntil:    validUntil,
		IsActive:      true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}, nil
}

// IsApplicable prüft ob eine Regel zu einem Zeitpunkt anwendbar ist
func (r *PriceRule) IsApplicable(at time.Time) bool {
	return r.IsActive &&
		(at.Equal(r.ValidFrom) || at.After(r.ValidFrom)) &&
		(at.Equal(r.ValidUntil) || at.Before(r.ValidUntil))
}

// CalculatePrice berechnet den finalen Preis basierend auf Regeln
// Core Business Logic für Pricing
func CalculatePrice(snapshot *ProductSnapshot, tier CustomerTier, rules []*PriceRule, at time.Time) (*PriceQuote, error) {
	if !snapshot.InStock {
		return nil, ErrProductNotAvailable
	}

	// Finde beste anwendbare Regel (höchste Priorität)
	var bestRule *PriceRule
	for _, rule := range rules {
		if rule.CustomerTier == tier && rule.IsApplicable(at) {
			if bestRule == nil || rule.Priority > bestRule.Priority {
				bestRule = rule
			}
		}
	}

	// Default: Kein Rabatt
	discount := Discount{Type: DiscountTypeNone}
	discountedPrice := snapshot.BasePrice

	// Wende Rabatt an wenn Regel gefunden
	if bestRule != nil {
		discount = Discount{
			Type:       bestRule.DiscountType,
			Value:      bestRule.DiscountValue,
			ReasonCode: bestRule.Name,
		}
		var err error
		discountedPrice, err = snapshot.BasePrice.ApplyDiscount(discount)
		if err != nil {
			return nil, err
		}
	}

	return &PriceQuote{
		ProductID:       snapshot.ProductID,
		SKU:             snapshot.SKU,
		BasePrice:       snapshot.BasePrice,
		DiscountedPrice: discountedPrice,
		Discount:        discount,
		CustomerTier:    tier,
		ValidUntil:      time.Now().Add(15 * time.Minute), // Quote gültig für 15min
		CalculatedAt:    time.Now(),
	}, nil
}

// Helper functions
func isValidCurrency(currency string) bool {
	// Simplified - in Production würde man gegen ISO 4217 validieren
	validCurrencies := map[string]bool{
		"EUR": true,
		"USD": true,
		"GBP": true,
	}
	return validCurrencies[currency]
}

func isValidTier(tier CustomerTier) bool {
	switch tier {
	case CustomerTierStandard, CustomerTierSilver, CustomerTierGold, CustomerTierPlatinum:
		return true
	default:
		return false
	}
}
