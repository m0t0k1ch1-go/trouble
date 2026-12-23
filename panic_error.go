package trouble

import (
	"errors"
	"fmt"
)

var (
	_ error = &panicError{}
)

type panicError struct {
	value any
}

// IsPanic reports whether any error in err's tree was returned by [Recover] or [Builder.Recover].
func IsPanic(err error) bool {
	_, ok := errors.AsType[*panicError](err)

	return ok
}

func (e *panicError) Error() string {
	return fmt.Sprintf("panic: %v", e.value)
}

func (e *panicError) Unwrap() error {
	err, _ := e.value.(error)

	return err
}
