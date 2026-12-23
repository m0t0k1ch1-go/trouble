package trouble

import (
	"errors"
	"fmt"
)

var (
	_ error                       = &panicError{}
	_ interface{ Unwrap() error } = &panicError{}
)

type panicError struct {
	value any
}

func newPanicError(v any) error {
	return &panicError{
		value: v,
	}
}

func (e *panicError) Error() string {
	return fmt.Sprintf("panic: %v", e.value)
}

func (e *panicError) Unwrap() error {
	err, ok := e.value.(error)
	if !ok {
		return nil
	}

	return err
}

// IsPanic reports whether any error in err's tree was returned by [Recover] or [Builder.Recover].
func IsPanic(err error) bool {
	_, ok := errors.AsType[*panicError](err)

	return ok
}
