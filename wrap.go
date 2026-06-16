package go_apperr

import "fmt"

func Wrap(err error, msg string, args ...any) error {
	if err == nil {
		return nil
	}
	all := append(make([]any, 0, len(args)+1), args...)
	all = append(all, err)
	return fmt.Errorf(msg+": %w", all...)
}

func WrapCode(err error, code Code, msg string, args ...any) *Error {
	return New(code, msg, args...).WithErr(err)
}
