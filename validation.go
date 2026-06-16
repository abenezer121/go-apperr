package go_apperr

import (
	"fmt"
	"strings"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   any    `json:"value,omitempty"`
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("field %q: %s", e.Field, e.Message)
}

type ValidationError struct {
	Errors []*FieldError
}

func (v *ValidationError) Error() string {
	if len(v.Errors) == 0 {
		return "validation error"
	}
	if len(v.Errors) == 1 {
		return v.Errors[0].Error()
	}
	parts := make([]string, len(v.Errors))
	for i, e := range v.Errors {
		parts[i] = e.Error()
	}
	return fmt.Sprintf("%d validation errors: %s", len(v.Errors), strings.Join(parts, "; "))
}

func (v *ValidationError) Add(field, message string, value ...any) *ValidationError {
	fe := &FieldError{Field: field, Message: message}
	if len(value) > 0 {
		fe.Value = value[0]
	}
	v.Errors = append(v.Errors, fe)
	return v
}

func (v *ValidationError) HasErrors() bool {
	return len(v.Errors) > 0
}

func (v *ValidationError) ToError() error {
	if !v.HasErrors() {
		return nil
	}
	return v
}

func NewValidationError() *ValidationError {
	return &ValidationError{}
}
