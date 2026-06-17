package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	apperr "github.com/abenezer121/go-apperr"
)

// 1. Define your project-specific error codes
const (
	CodeInsufficientFunds apperr.Code = "INSUFFICIENT_FUNDS"
	CodeCardDeclined      apperr.Code = "CARD_DECLINED"
	CodeOrderExpired      apperr.Code = "ORDER_EXPIRED"
)

// 2. Register them so apperr.WriteHTTP knows what HTTP status to return
func init() {
	apperr.RegisterHTTPStatus(CodeInsufficientFunds, http.StatusPaymentRequired) // 402
	apperr.RegisterHTTPStatus(CodeCardDeclined, http.StatusPaymentRequired)      // 402
	apperr.RegisterHTTPStatus(CodeOrderExpired, http.StatusGone)                 // 410
}

// Mocked external dependencies for the example
var (
	ErrGatewayCardDeclined      = errors.New("gateway: card declined")
	ErrGatewayInsufficientFunds = errors.New("gateway: insufficient funds")
)

// Order represents a database model
type Order struct {
	ID     string
	Total  int
	Status string
}

// PaymentGateway is an interface for your payment provider (e.g., Stripe)
type PaymentGateway interface {
	Charge(ctx context.Context, amount int, cardLast4 string) (string, error)
}

// OrderRepository handles DB operations
type OrderRepository interface {
	GetOrderByID(ctx context.Context, id string) (*Order, error)
	UpdateOrderStatus(ctx context.Context, id string, status string) error
}

// PaymentService holds dependencies
type PaymentService struct {
	gateway PaymentGateway
	repo    OrderRepository
}

// ChargeCard is the full business logic handler
func (s *PaymentService) ChargeCard(ctx context.Context, orderID string, cardLast4 string) error {
	// 1. Fetch order from the database (Repository Layer integration)
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		// If the repo already returned an apperr (like CodeNotFound),
		// %w preserves it. We just add service context.
		return fmt.Errorf("payment service: fetching order %s: %w", orderID, err)
	}

	// 2. Business Logic Validation
	if order.Status == "EXPIRED" {
		// Return your custom code. apperr.WriteHTTP will automatically return 410 Gone
		return apperr.New(CodeOrderExpired, "order %s has expired and cannot be charged", orderID).
			WithField("order_id", orderID).
			WithField("current_status", order.Status)
	}

	// 3. Call external payment gateway
	chargeID, err := s.gateway.Charge(ctx, order.Total, cardLast4)
	if err != nil {
		// Translate the external gateway errors into your custom domain codes
		if errors.Is(err, ErrGatewayCardDeclined) {
			return apperr.New(CodeCardDeclined, "card ending in %s was declined", cardLast4).
				WithField("order_id", orderID).
				WithField("card_last4", cardLast4)
		}

		if errors.Is(err, ErrGatewayInsufficientFunds) {
			return apperr.New(CodeInsufficientFunds, "insufficient funds on card %s", cardLast4).
				WithField("order_id", orderID)
		}

		// If it's an unknown gateway error (e.g., timeout, 500), wrap it as Internal.
		// The original error is preserved for logs, but hidden from the client.
		return apperr.Internal(err, "charging order %s via gateway", orderID)
	}

	// 4. Update database with success
	// In a real app, you'd save the chargeID and update status to "PAID"
	if err := s.repo.UpdateOrderStatus(ctx, orderID, "PAID"); err != nil {
		// CRITICAL STATE: The card was charged, but our DB update failed!
		// We return an Internal error, and attach the chargeID to fields so
		// it shows up in structured logs for manual reconciliation.
		return apperr.Internal(err, "CRITICAL: card charged (chargeID: %s) but DB update failed for order %s", chargeID, orderID).
			WithField("order_id", orderID).
			WithField("charge_id", chargeID).
			WithRetryable(false)
	}

	return nil
}
