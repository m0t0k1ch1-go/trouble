package trouble

import (
	"runtime"
	"slices"
)

var (
	_ error = &structuredError{}
)

const (
	maxStackDepth = 100
)

type structuredError struct {
	msg string
	err error
	pcs []uintptr
}

func newStructuredError(msg string, err error) error {
	var pcs [maxStackDepth]uintptr
	// Skip runtime.Callers, newStructuredError, and the exported function calling it.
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
	// Error trackers such as sentry-go call this method via reflection.
	return slices.Clone(e.pcs)
}

func branchesOf(err error) []error {
	if err, ok := err.(interface{ Unwrap() []error }); ok {
		return err.Unwrap()
	}

	return nil
}
