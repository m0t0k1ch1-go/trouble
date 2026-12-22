package trouble

import (
	"errors"
	"fmt"
)

// New returns a new error with the given message.
func New(msg string) error {
	return newStructuredError(msg, nil)
}

// Errorf returns a new error with a message formatted according to the given format specifier.
// It supports %w in the same way as [fmt.Errorf].
func Errorf(format string, args ...any) error {
	err := fmt.Errorf(format, args...)
	if errors.Unwrap(err) == nil && len(branchesOf(err)) == 0 {
		return newStructuredError(err.Error(), nil)
	}

	return newStructuredError("", err)
}

// Wrapf returns a new error that wraps err with a message formatted according to the given format specifier.
// It returns nil if err is nil.
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	return newStructuredError(fmt.Sprintf(format, args...), err)
}

// Join returns a new error that wraps the given errors.
// It returns nil if every given error is nil.
func Join(errs ...error) error {
	err := errors.Join(errs...)
	if err == nil {
		return nil
	}

	return newStructuredError("", err)
}
