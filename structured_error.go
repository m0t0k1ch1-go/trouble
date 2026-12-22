package trouble

import (
	"errors"
	"fmt"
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
	attrs []attribute
	msg   string
	err   error
	pcs   []uintptr
}

func newStructuredError(attrs []attribute, msg string, err error) error {
	var pcs [maxStackDepth]uintptr

	// skip runtime.Callers, newStructuredError, the function that calls newStructuredError, and the exported function or method
	n := runtime.Callers(4, pcs[:])

	return &structuredError{
		attrs: attrs,
		msg:   msg,
		err:   err,
		pcs:   slices.Clone(pcs[:n]),
	}
}

func newWith(attrs []attribute, msg string) error {
	return newStructuredError(attrs, msg, nil)
}

func errorfWith(attrs []attribute, format string, args ...any) error {
	err := fmt.Errorf(format, args...)

	switch err.(type) {
	case interface{ Unwrap() error }, interface{ Unwrap() []error }:
		return newStructuredError(attrs, "", err)
	default:
		return newStructuredError(attrs, err.Error(), nil)
	}
}

func wrapfWith(attrs []attribute, err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	return newStructuredError(attrs, fmt.Sprintf(format, args...), err)
}

func joinWith(attrs []attribute, errs ...error) error {
	err := errors.Join(errs...)
	if err == nil {
		return nil
	}

	return newStructuredError(attrs, "", err)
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
