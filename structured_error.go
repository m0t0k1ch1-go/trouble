package trouble

import (
	"errors"
	"fmt"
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
		fmt.Fprintf(s, "%s\n\n%s", e.Error(), detailsOf(e, nil))

		return
	}

	fmt.Fprintf(s, fmt.FormatString(s, verb), e.Error())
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
	frames := []string{}

	callersFrames := runtime.CallersFrames(e.pcs)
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

func detailsOf(err error, outerFrames []string) string {
	entries := []string{}

	for ; err != nil; err = errors.Unwrap(err) {
		switch err := err.(type) {
		case *structuredError:
			sections := []string{}
			if len(err.attrs) > 0 {
				sections = append(sections, attributesSection(err.attrs))
			}
			{
				frames := err.frames()
				sections = append(sections, stackTraceSection(frames, outerFrames))
				outerFrames = frames
			}

			entries = append(entries, err.title()+"\n"+indent(strings.Join(sections, "\n")))
		case interface{ Unwrap() []error }:
			section := errorsSection(err.Unwrap(), outerFrames)
			if len(entries) == 0 {
				return section
			}

			entries[len(entries)-1] += "\n" + indent(section)
		}
	}

	return strings.Join(entries, "\n")
}

func attributesSection(attrs []attribute) string {
	lines := []string{}
	for _, attr := range attrs {
		lines = append(lines, fmt.Sprintf("%s: %v", attr.key, attr.value))
	}

	return "attributes:\n" + indent(strings.Join(lines, "\n"))
}

func stackTraceSection(frames, outerFrames []string) string {
	n := 0
	for n < min(len(frames), len(outerFrames)) && frames[len(frames)-1-n] == outerFrames[len(outerFrames)-1-n] {
		n++
	}

	lines := frames[:len(frames)-n]
	if n > 0 {
		lines = slices.Concat(lines, []string{fmt.Sprintf("... %d more", n)})
	}

	return "stacktrace:\n" + indent(strings.Join(lines, "\n"))
}

func errorsSection(errs []error, outerFrames []string) string {
	items := []string{}
	for i, err := range errs {
		if err == nil {
			continue
		}

		item := fmt.Sprintf("[%d] %s", i, strings.ReplaceAll(err.Error(), "\n", "\n    "))
		if details := detailsOf(err, outerFrames); len(details) > 0 {
			item += "\n" + indent(details)
		}

		items = append(items, item)
	}

	return "errors:\n" + indent(strings.Join(items, "\n"))
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
