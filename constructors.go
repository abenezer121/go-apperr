package go_apperr

import (
	"fmt"
	"time"
)

func New(code Code, msg string, args ...any) *Error {
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(msg, args...),
		Time:    time.Now(),
	}
}

func NotFound(msg string, args ...any) *Error {
	return New(CodeNotFound, msg, args...)
}

func AlreadyExists(msg string, args ...any) *Error {
	return New(CodeAlreadyExists, msg, args...)
}

func InvalidInput(msg string, args ...any) *Error {
	return New(CodeInvalidInput, msg, args...)
}

func Unauthorized(msg string, args ...any) *Error {
	return New(CodeUnauthorized, msg, args...)
}

func Forbidden(msg string, args ...any) *Error {
	return New(CodeForbidden, msg, args...)
}

func Conflict(msg string, args ...any) *Error {
	return New(CodeConflict, msg, args...)
}

func RateLimited(msg string, args ...any) *Error {
	return New(CodeRateLimited, msg, args...).WithRetryable(true)
}

func Unavailable(msg string, args ...any) *Error {
	return New(CodeUnavailable, msg, args...).WithRetryable(true)
}

func Timeout(msg string, args ...any) *Error {
	return New(CodeTimeout, msg, args...).WithRetryable(true)
}

func FailedDependency(msg string, args ...any) *Error {
	return New(CodeFailedDependency, msg, args...)
}

// Internal wraps an unexpected error. The original error is preserved
// in the chain for logging but never exposed to clients.
func Internal(err error, msg string, args ...any) *Error {
	return New(CodeInternal, msg, args...).WithErr(err)
}
