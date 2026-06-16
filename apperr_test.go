package go_apperr

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestErrorWrapping(t *testing.T) {
	base := fmt.Errorf("connection refused")
	err := Internal(base, "charging order %s", "ord_123")

	if !errors.Is(err, base) {
		t.Error("errors.Is should find base error through chain")
	}

	if !errors.Is(err, ErrInternal) {
		t.Error("errors.Is should match by code")
	}
}

func TestSentinelMatching(t *testing.T) {
	err := NotFound("order %s not found", "ord_456")
	if !errors.Is(err, ErrNotFound) {
		t.Error("NotFound() should match ErrNotFound sentinel")
	}
}

func TestValidationError(t *testing.T) {
	v := NewValidationError().
		Add("email", "invalid format", "not-an-email").
		Add("age", "must be positive", -1)

	err := v.ToError()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatal("errors.As should find ValidationError")
	}
	if len(ve.Errors) != 2 {
		t.Fatalf("expected 2 field errors, got %d", len(ve.Errors))
	}
}

func TestRetryable(t *testing.T) {
	if IsRetryable(NotFound("nope")) {
		t.Error("NotFound should not be retryable")
	}
	if !IsRetryable(Unavailable("db down")) {
		t.Error("Unavailable should be retryable")
	}
	if IsRetryable(context.Canceled) {
		t.Error("context.Canceled should not be retryable")
	}
}

func TestWithFields(t *testing.T) {
	err := Conflict("order %s already paid", "ord_789").
		WithField("order_id", "ord_789").
		WithField("attempt", 3)

	var appErr *Error
	if !errors.As(err, &appErr) {
		t.Fatal("should be *Error")
	}
	if appErr.Fields["order_id"] != "ord_789" {
		t.Error("order_id field not set")
	}
}

func TestWrapCode(t *testing.T) {
	dbErr := fmt.Errorf("connection reset")
	err := WrapCode(dbErr, CodeUnavailable, "querying orders")

	var appErr *Error
	if !errors.As(err, &appErr) {
		t.Fatal("WrapCode should return *Error")
	}
	if appErr.Code != CodeUnavailable {
		t.Error("code should be Unavailable")
	}
	if !IsRetryable(err) {
		t.Error("Unavailable should be retryable")
	}

	if !errors.Is(err, dbErr) {
		t.Error("original error should be in chain")
	}
}
