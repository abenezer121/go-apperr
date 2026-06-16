package go_apperr

var (
	ErrNotFound         = New(CodeNotFound, "not found")
	ErrAlreadyExists    = New(CodeAlreadyExists, "already exists")
	ErrInvalidInput     = New(CodeInvalidInput, "invalid input")
	ErrUnauthorized     = New(CodeUnauthorized, "unauthorized")
	ErrForbidden        = New(CodeForbidden, "forbidden")
	ErrConflict         = New(CodeConflict, "conflict")
	ErrRateLimited      = New(CodeRateLimited, "rate limited").WithRetryable(true)
	ErrUnavailable      = New(CodeUnavailable, "unavailable").WithRetryable(true)
	ErrTimeout          = New(CodeTimeout, "timeout").WithRetryable(true)
	ErrFailedDependency = New(CodeFailedDependency, "failed dependency")
	ErrInternal         = New(CodeInternal, "internal error")
)
