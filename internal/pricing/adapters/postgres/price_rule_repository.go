package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/pricing/domain"
)

// PriceRuleRepository ist die PostgreSQL-Implementierung
type PriceRuleRepository struct {
	pool   *pgxpool.Pool
	logger observability.Logger
}

func NewPriceRuleRepository(pool *pgxpool.Pool, logger observability.Logger) *PriceRuleRepository {
	return &PriceRuleRepository{
		pool:   pool,
		logger: logger.With(observability.String("component", "price_rule_repository")),
	}
}

// Save speichert oder aktualisiert eine Price Rule
func (r *PriceRuleRepository) Save(ctx context.Context, rule *domain.PriceRule) error {
	query := `
		INSERT INTO price_rules (
			id, name, description, priority, customer_tier,
			discount_type, discount_value, valid_from, valid_until,
			is_active, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			priority = EXCLUDED.priority,
			customer_tier = EXCLUDED.customer_tier,
			discount_type = EXCLUDED.discount_type,
			discount_value = EXCLUDED.discount_value,
			valid_from = EXCLUDED.valid_from,
			valid_until = EXCLUDED.valid_until,
			is_active = EXCLUDED.is_active,
			updated_at = EXCLUDED.updated_at
	`

	_, err := r.pool.Exec(ctx, query,
		rule.ID,
		rule.Name,
		rule.Description,
		rule.Priority,
		string(rule.CustomerTier),
		string(rule.DiscountType),
		rule.DiscountValue,
		rule.ValidFrom,
		rule.ValidUntil,
		rule.IsActive,
		rule.CreatedAt,
		rule.UpdatedAt,
	)

	if err != nil {
		r.logger.Error("failed to save price rule", err,
			observability.UUID("rule_id", rule.ID),
		)
		return fmt.Errorf("failed to save price rule: %w", err)
	}

	return nil
}

// FindByID findet eine Rule anhand der ID
func (r *PriceRuleRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.PriceRule, error) {
	query := `
		SELECT 
			id, name, description, priority, customer_tier,
			discount_type, discount_value, valid_from, valid_until,
			is_active, created_at, updated_at
		FROM price_rules
		WHERE id = $1
	`

	var rule domain.PriceRule
	var tierStr, discountTypeStr string

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&rule.ID,
		&rule.Name,
		&rule.Description,
		&rule.Priority,
		&tierStr,
		&discountTypeStr,
		&rule.DiscountValue,
		&rule.ValidFrom,
		&rule.ValidUntil,
		&rule.IsActive,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("price rule not found")
		}
		return nil, fmt.Errorf("failed to find price rule: %w", err)
	}

	rule.CustomerTier = domain.CustomerTier(tierStr)
	rule.DiscountType = domain.DiscountType(discountTypeStr)

	return &rule, nil
}

// FindApplicableRules findet alle aktiven Regeln für ein Tier
func (r *PriceRuleRepository) FindApplicableRules(ctx context.Context, tier domain.CustomerTier) ([]*domain.PriceRule, error) {
	query := `
		SELECT 
			id, name, description, priority, customer_tier,
			discount_type, discount_value, valid_from, valid_until,
			is_active, created_at, updated_at
		FROM price_rules
		WHERE customer_tier = $1
		  AND is_active = TRUE
		ORDER BY priority DESC
	`

	rows, err := r.pool.Query(ctx, query, string(tier))
	if err != nil {
		r.logger.Error("failed to find applicable rules", err,
			observability.String("tier", string(tier)),
		)
		return nil, fmt.Errorf("failed to find applicable rules: %w", err)
	}
	defer rows.Close()

	var rules []*domain.PriceRule
	for rows.Next() {
		var rule domain.PriceRule
		var tierStr, discountTypeStr string

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.Description,
			&rule.Priority,
			&tierStr,
			&discountTypeStr,
			&rule.DiscountValue,
			&rule.ValidFrom,
			&rule.ValidUntil,
			&rule.IsActive,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}

		rule.CustomerTier = domain.CustomerTier(tierStr)
		rule.DiscountType = domain.DiscountType(discountTypeStr)

		rules = append(rules, &rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rules: %w", err)
	}

	return rules, nil
}

// List listet alle Regeln mit Pagination
func (r *PriceRuleRepository) List(ctx context.Context, limit, offset int) ([]*domain.PriceRule, error) {
	query := `
		SELECT 
			id, name, description, priority, customer_tier,
			discount_type, discount_value, valid_from, valid_until,
			is_active, created_at, updated_at
		FROM price_rules
		ORDER BY priority DESC, created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list rules: %w", err)
	}
	defer rows.Close()

	var rules []*domain.PriceRule
	for rows.Next() {
		var rule domain.PriceRule
		var tierStr, discountTypeStr string

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.Description,
			&rule.Priority,
			&tierStr,
			&discountTypeStr,
			&rule.DiscountValue,
			&rule.ValidFrom,
			&rule.ValidUntil,
			&rule.IsActive,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}

		rule.CustomerTier = domain.CustomerTier(tierStr)
		rule.DiscountType = domain.DiscountType(discountTypeStr)

		rules = append(rules, &rule)
	}

	return rules, rows.Err()
}

// Helper um abgelaufene Regeln zu deaktivieren (könnte als Cron Job laufen)
func (r *PriceRuleRepository) DeactivateExpiredRules(ctx context.Context) (int, error) {
	query := `
		UPDATE price_rules
		SET is_active = FALSE, updated_at = NOW()
		WHERE is_active = TRUE
		  AND valid_until < $1
	`

	result, err := r.pool.Exec(ctx, query, time.Now())
	if err != nil {
		return 0, fmt.Errorf("failed to deactivate expired rules: %w", err)
	}

	return int(result.RowsAffected()), nil
}
