package services

import (
	"context"
	"errors"

	"github.com/DanielPopoola/ficmart-payment-gateway/internal/application"
	"github.com/DanielPopoola/ficmart-payment-gateway/internal/domain"
	"github.com/DanielPopoola/ficmart-payment-gateway/internal/infrastructure/bank"
	"github.com/DanielPopoola/ficmart-payment-gateway/internal/infrastructure/persistence/postgres"
)

// RefundService coordinates refund processing for captured payments.
type RefundService struct {
	paymentRepo     *postgres.PaymentRepository
	idempotencyRepo *postgres.IdempotencyRepository
	bankClient      bank.BankClient
	db              *postgres.DB
}

// NewRefundService builds a RefundService with required collaborators.
func NewRefundService(
	paymentRepo *postgres.PaymentRepository,
	idempotencyRepo *postgres.IdempotencyRepository,
	bankClient bank.BankClient,
	db *postgres.DB,
) *RefundService {
	return &RefundService{
		paymentRepo:     paymentRepo,
		idempotencyRepo: idempotencyRepo,
		bankClient:      bankClient,
		db:              db,
	}
}

// Refund transitions a captured payment to refunded and stores the resulting response for idempotency.
func (s *RefundService) Refund(ctx context.Context, paymentID, idempotencyKey string) (*domain.Payment, error) {
	requestHash := ComputeHash(paymentID)

	cachedPayment, isCached, err := checkIdempotency(
		ctx,
		s.idempotencyRepo,
		s.paymentRepo,
		idempotencyKey,
		requestHash,
	)
	if err != nil {
		return nil, err
	}
	if isCached {
		return cachedPayment, nil
	}

	payment, err := markPaymentTransitioning(
		ctx,
		s.db,
		s.paymentRepo,
		s.idempotencyRepo,
		paymentID,
		idempotencyKey,
		requestHash,
		func(p *domain.Payment) error {
			return p.MarkRefunding()
		},
	)
	if err != nil {
		if errors.Is(err, postgres.ErrDuplicateIdempotencyKey) {
			return waitForCompletion(ctx, s.idempotencyRepo, s.paymentRepo, idempotencyKey)
		}
		return nil, err
	}
	bankReq := bank.RefundRequest{
		Amount:    payment.AmountCents,
		CaptureID: *payment.BankCaptureID,
	}

	bankResp, err := s.bankClient.Refund(ctx, bankReq, idempotencyKey)
	if err != nil {
		return payment, HandleBankFailure(
			ctx,
			s.db,
			s.paymentRepo,
			s.idempotencyRepo,
			payment,
			idempotencyKey,
			err,
		)
	}
	if err := payment.Refund(bankResp.RefundID, bankResp.RefundedAt); err != nil {
		return nil, application.NewInvalidStateError(err)
	}

	if err := FinalizePayment(ctx, s.db, s.paymentRepo, s.idempotencyRepo, payment, idempotencyKey, bankResp); err != nil {
		return payment, err
	}

	return payment, nil
}
