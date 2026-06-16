package go_apperr

import (
	"context"
	"errors"
	"log/slog"
)

func LogAttrs(err error) []slog.Attr {
	var appErr *Error
	if !errors.As(err, &appErr) {
		return []slog.Attr{
			slog.String("error", err.Error()),
		}
	}

	attrs := []slog.Attr{
		slog.String("error_code", string(appErr.Code)),
		slog.String("error_message", appErr.Message),
		slog.Time("error_time", appErr.Time),
	}
	if appErr.Err != nil {
		attrs = append(attrs, slog.String("cause", appErr.Err.Error()))
	}
	if appErr.retryable {
		attrs = append(attrs, slog.Bool("retryable", true))
	}
	for k, v := range appErr.Fields {
		attrs = append(attrs, slog.Any(k, v))
	}
	return attrs
}

func Log(ctx context.Context, logger *slog.Logger, msg string, err error) {
	level := slog.LevelError

	var appErr *Error
	if errors.As(err, &appErr) {
		switch appErr.Code {
		case CodeNotFound, CodeConflict, CodeAlreadyExists,
			CodeInvalidInput, CodeUnauthorized, CodeForbidden:
			level = slog.LevelInfo
		case CodeUnavailable, CodeTimeout, CodeRateLimited:
			level = slog.LevelWarn
		}
	}

	logger.LogAttrs(ctx, level, msg, LogAttrs(err)...)
}
