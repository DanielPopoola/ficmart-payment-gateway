package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrDuplicateIdempotencyKey = errors.New("duplicate transaction")
var ErrIdempotencyMismatch = errors.New("idempotency key mismatch")

// IdempotencyRepository persists idempotency locks and cached responses.
type IdempotencyRepository struct {
	db *DB
}

// NewIdempotencyRepository creates an IdempotencyRepository bound to db.
func NewIdempotencyRepository(db *DB) *IdempotencyRepository {
	return &IdempotencyRepository{db: db}
}

// AcquireLock inserts a lock row for an idempotent request.
func (r *IdempotencyRepository) AcquireLock(ctx context.Context, tx pgx.Tx, key, paymentID, requestHash string) error {
	query := `
		INSERT INTO idempotency_keys (key, payment_id, request_hash, locked_at)
		VALUES ($1, $2, $3, $4)
	`

	_, err := tx.Exec(ctx, query, key, paymentID, requestHash, time.Now())
	if err != nil {
		if IsUniqueViolation(err) {
			return ErrDuplicateIdempotencyKey
		}
		return fmt.Errorf("failed to acquire idempotency lock: %w", err)
	}

	return nil
}

// FindByKey retrieves an idempotency key record, or nil if it does not exist.
func (r *IdempotencyRepository) FindByKey(ctx context.Context, key string) (*IdempotencyKey, error) {
	query := `
        SELECT key, payment_id, request_hash, locked_at, response_payload
        FROM idempotency_keys
        WHERE key = $1
    `
	var i IdempotencyKey

	err := r.db.QueryRow(ctx, query, key).Scan(
		&i.Key,
		&i.PaymentID,
		&i.RequestHash,
		&i.LockedAt,
		&i.ResponsePayload,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &i, nil
}

// StoreResponse saves the serialized response payload for a completed idempotent request.
func (r *IdempotencyRepository) StoreResponse(ctx context.Context, tx pgx.Tx, key string, responsePayload []byte) error {
	query := `
		UPDATE idempotency_keys
		SET response_payload = $1
		WHERE key = $2
	`
	_, err := tx.Exec(ctx, query, responsePayload, key)
	if err != nil {
		return fmt.Errorf("failed to store idempotency response: %w", err)
	}

	return nil
}

// ReleaseLock clears the in-flight lock marker for an idempotency key.
func (r *IdempotencyRepository) ReleaseLock(ctx context.Context, tx pgx.Tx, key string) error {
	query := `
        UPDATE idempotency_keys
        SET locked_at = NULL
        WHERE key = $1
    `

	_, err := tx.Exec(ctx, query, key)
	if err != nil {
		return fmt.Errorf("failed to release idempotency lock: %w", err)
	}

	return nil
}
