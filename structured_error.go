package trouble

import (
	"runtime"
	"slices"
)

const (
	maxStackDepth = 100
)

var (
	_ error                               = &structuredError{}
	_ interface{ StackTrace() []uintptr } = &structuredError{} // sentry-go calls StackTrace via reflection to extract the stack trace
)

type structuredError struct {
	msg string
	err error
	pcs []uintptr
}

func newStructuredError(msg string, err error) error {
	var pcs [maxStackDepth]uintptr

	// skip runtime.Callers, newStructuredError, and the exported function that calls newStructuredError
	n := runtime.Callers(3, pcs[:])

	return &structuredError{
		msg: msg,
		err: err,
		pcs: slices.Clone(pcs[:n]),
	}
}

func (e *structuredError) Error() string {
	if e.err == nil {
		return e.msg
	}
	if len(e.msg) == 0 {
		return e.err.Error()
	}

	return e.msg + ": " + e.err.Error()
}

func (e *structuredError) Unwrap() error {
	return e.err
}

func (e *structuredError) StackTrace() []uintptr {
	return slices.Clone(e.pcs)
}
