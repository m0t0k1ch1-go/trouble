package trouble

import (
	"errors"
	"fmt"
)

// New returns a new error with the given message.
// It captures the stack trace of the caller.
func New(msg string) error {
	return newStructuredError(msg, nil)
}

// Errorf returns a new error with a message formatted according to the given format specifier.
// It captures the stack trace of the caller.
// It supports %w, as in [fmt.Errorf].
func Errorf(format string, args ...any) error {
	err := fmt.Errorf(format, args...)

	switch err.(type) {
	case interface{ Unwrap() error }, interface{ Unwrap() []error }:
		return newStructuredError("", err)
	default:
		return newStructuredError(err.Error(), nil)
	}
}

// Wrapf returns a new error that wraps err with a message formatted according to the given format specifier.
// It captures the stack trace of the caller.
// It returns nil if err is nil.
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	return newStructuredError(fmt.Sprintf(format, args...), err)
}

// Join returns a new error that wraps the given errors.
// It captures the stack trace of the caller.
// It discards nil errors and returns nil if every given error is nil.
func Join(errs ...error) error {
	err := errors.Join(errs...)
	if err == nil {
		return nil
	}

	return newStructuredError("", err)
}
