package trouble

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"slices"
	"strings"
)

var (
	_ error          = &troubleError{}
	_ fmt.Formatter  = &troubleError{}
	_ slog.LogValuer = &troubleError{}
)

const (
	maxStackDepth = 100
)

type troubleError struct {
	msg string
	err error
	pcs []uintptr
}

func newTroubleError(msg string, err error) error {
	var pcs [maxStackDepth]uintptr
	// Skip runtime.Callers, newTroubleError, and the exported function calling it.
	n := runtime.Callers(3, pcs[:])

	return &troubleError{
		msg: msg,
		err: err,
		pcs: slices.Clone(pcs[:n]),
	}
}

func (e *troubleError) Error() string {
	if e.err == nil {
		return e.msg
	}
	if len(e.msg) == 0 {
		return e.err.Error()
	}

	return e.msg + ": " + e.err.Error()
}

func (e *troubleError) Unwrap() error {
	return e.err
}

func (e *troubleError) StackTrace() []uintptr {
	// Error trackers such as sentry-go call this method via reflection.
	return slices.Clone(e.pcs)
}

func (e *troubleError) Format(s fmt.State, verb rune) {
	if verb == 'v' && s.Flag('+') {
		r := newReport(e, nil)
		fmt.Fprintf(s, "%s\n", r.Message)
		r.writeDetails(s, "")

		return
	}

	fmt.Fprintf(s, fmt.FormatString(s, verb), e.Error())
}

func (e *troubleError) LogValue() slog.Value {
	r := newReport(e, nil)

	attrs := []slog.Attr{
		slog.String("message", r.Message),
		slog.String("stacktrace", r.Stacktrace),
	}
	if len(r.Errors) > 0 {
		attrs = append(attrs, slog.Any("errors", r.Errors))
	}

	return slog.GroupValue(attrs...)
}

func (e *troubleError) title() string {
	if len(e.msg) > 0 {
		return e.msg
	}
	if len(branchesOf(e.err)) > 0 {
		return "joined errors"
	}

	return e.Error()
}

func (e *troubleError) frames() []string {
	frames := []string{}

	iter := runtime.CallersFrames(e.pcs)
	for {
		frame, more := iter.Next()
		if !strings.HasPrefix(frame.Function, "runtime.") {
			frames = append(frames, fmt.Sprintf("%s\n\t%s:%d", frame.Function, frame.File, frame.Line))
		}
		if !more {
			return frames
		}
	}
}

type report struct {
	Message    string   `json:"message"`
	Stacktrace string   `json:"stacktrace,omitempty"`
	Errors     []report `json:"errors,omitempty"`
}

func newReport(err error, outerFrames []string) report {
	r := report{
		Message: err.Error(),
	}

	// Follow the chain until it branches. Each branch gets its own report.
	var (
		troubleErrs []*troubleError
		branches    []error
	)
	for err != nil {
		if troubleErr, ok := err.(*troubleError); ok {
			troubleErrs = append(troubleErrs, troubleErr)
		}

		branches = branchesOf(err)
		err = errors.Unwrap(err)
	}

	{
		lines := []string{}
		prevFrames := outerFrames
		for _, troubleErr := range slices.Backward(troubleErrs) {
			frames := troubleErr.frames()
			n := countCommonFrames(frames, prevFrames)

			lines = append(lines, troubleErr.title())
			lines = append(lines, frames[:len(frames)-n]...)
			if n > 0 {
				lines = append(lines, fmt.Sprintf("... %d more", n))
			}

			prevFrames = frames
		}

		r.Stacktrace = strings.Join(lines, "\n")
	}

	if len(troubleErrs) > 0 {
		outerFrames = troubleErrs[len(troubleErrs)-1].frames()
	}
	for _, branch := range branches {
		if branch != nil {
			r.Errors = append(r.Errors, newReport(branch, outerFrames))
		}
	}

	return r
}

func (r report) writeDetails(w io.Writer, indent string) {
	if len(r.Stacktrace) > 0 {
		fmt.Fprintf(w, "\n%sstacktrace:\n%s  %s", indent, indent, strings.ReplaceAll(r.Stacktrace, "\n", "\n"+indent+"  "))
	}
	if len(r.Errors) > 0 {
		fmt.Fprintf(w, "\n%serrors:", indent)
		for i, e := range r.Errors {
			fmt.Fprintf(w, "\n%s  [%d] %s", indent, i, strings.ReplaceAll(e.Message, "\n", "\n"+indent+"      "))
			e.writeDetails(w, indent+"    ")
		}
	}
}

func countCommonFrames(frames, prevFrames []string) int {
	n := 0
	// The first frame is never counted so that it is always shown.
	for n < min(len(frames)-1, len(prevFrames)) && frames[len(frames)-1-n] == prevFrames[len(prevFrames)-1-n] {
		n++
	}

	return n
}

func branchesOf(err error) []error {
	if err, ok := err.(interface{ Unwrap() []error }); ok {
		return err.Unwrap()
	}

	return nil
}
