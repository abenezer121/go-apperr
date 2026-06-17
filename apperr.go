package go_apperr

import (
	"errors"
	"fmt"
	"time"
)

type Code string

type Error struct {
	Code         Code              // machine-readable: "NOT_FOUND", "CONFLICT"
	Message      string            // human-readable, safe to expose to clients
	Translations map[string]string // localization map, e.g., {"en-US": "...", "am-ET": "..."}
	Namespace    string            // e.g., "ServerError", "RequestError"
	Err          error             // underlying cause (never serialized to clients)
	Fields       map[string]any    // structured metadata for logging
	Time         time.Time         // when the error occurred
	retryable    bool              // whether callers should retry
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Is(target error) bool {
	var t *Error
	if errors.As(target, &t) {
		return e.Code == t.Code
	}
	return false
}

func (e *Error) WithField(key string, value any) *Error {
	if e.Fields == nil {
		e.Fields = make(map[string]any)
	}
	e.Fields[key] = value
	return e
}

func (e *Error) WithErr(err error) *Error {
	e.Err = err
	return e
}

func (e *Error) WithRetryable(r bool) *Error {
	e.retryable = r
	return e
}

func (e *Error) IsRetryable() bool { return e.retryable }

func (e *Error) WithNamespace(ns string) *Error {
	e.Namespace = ns
	return e
}

func (e *Error) WithTranslation(locale, message string) *Error {
	if e.Translations == nil {
		e.Translations = make(map[string]string)
	}
	e.Translations[locale] = message
	return e
}
