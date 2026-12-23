package trouble

import (
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"strings"
)

const (
	maxStackDepth = 100
)

var (
	_ error                               = &structuredError{}
	_ interface{ Unwrap() error }         = &structuredError{}
	_ interface{ StackTrace() []uintptr } = &structuredError{} // sentry-go calls StackTrace via reflection to extract the stack trace
	_ fmt.Formatter                       = &structuredError{}
	_ slog.LogValuer                      = &structuredError{}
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

func (e *structuredError) Format(s fmt.State, verb rune) {
	if verb == 'v' && s.Flag('+') {
		r := newReport(e)
		fmt.Fprintf(s, "%s\n\n%s", r.msg, r.body())
		return
	}

	fmt.Fprintf(s, fmt.FormatString(s, verb), e.Error())
}

func (e *structuredError) LogValue() slog.Value {
	return slog.AnyValue(newReport(e).logValue())
}

func (e *structuredError) title() string {
	if len(e.msg) > 0 {
		return e.msg
	}
	if _, ok := e.err.(interface{ Unwrap() []error }); ok {
		return "joined errors"
	}

	return e.Error()
}

func (e *structuredError) frames() []string {
	callersFrames := runtime.CallersFrames(e.pcs)
	frames := []string{}

	for {
		frame, more := callersFrames.Next()
		if !strings.HasPrefix(frame.Function, "runtime.") {
			frames = append(frames, fmt.Sprintf("%s\n\t%s:%d", frame.Function, frame.File, frame.Line))
		}
		if !more {
			return frames
		}
	}
}
