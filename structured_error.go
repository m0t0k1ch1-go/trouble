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
	_ interface{ Unwrap() error }         = &structuredError{}
	_ interface{ StackTrace() []uintptr } = &structuredError{} // sentry-go calls StackTrace via reflection to extract the stack trace
)

type structuredError struct {
	msg   string
	err   error
	attrs []attribute
	pcs   []uintptr
}

func newStructuredError(msg string, err error, attrs []attribute) error {
	var pcs [maxStackDepth]uintptr

	// Skip the four frames that should not appear at the top of the stack trace.
	// Usually, they are runtime.Callers, newStructuredError, the unexported method of Builder, and the exported function or method that calls it.
	// In Builder.recover, they are runtime.Callers, newStructuredError, the deferred function, and runtime.gopanic.
	n := runtime.Callers(4, pcs[:])

	return &structuredError{
		msg:   msg,
		err:   err,
		attrs: attrs,
		pcs:   slices.Clone(pcs[:n]),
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
