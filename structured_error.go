package trouble

import (
	"runtime"
	"slices"
)

var (
	_ error                               = &structuredError{}
	_ interface{ StackTrace() []uintptr } = &structuredError{}
)

const (
	callerSkip    = 3
	maxStackDepth = 100
)

type structuredError struct {
	msg string
	err error
	pcs []uintptr
}

func newStructuredError(msg string, err error) error {
	var pcs [maxStackDepth]uintptr
	n := runtime.Callers(callerSkip, pcs[:])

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
