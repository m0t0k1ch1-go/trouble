package trouble_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

var (
	fileLinePattern = regexp.MustCompile(`/[^\s"\\]*/(\w+\.go):\d+`)
)

type multiError []error

func (errs multiError) Error() string {
	return "multiple errors"
}

func (errs multiError) Unwrap() []error {
	return errs
}

func trimFileLines(s string) string {
	return fileLinePattern.ReplaceAllString(s, "$1")
}

func newError(msg string) error {
	return trouble.New(msg)
}

func newJoinedError(msg string) error {
	return trouble.Join(trouble.New(msg))
}

func TestTroubleError_StackTrace(t *testing.T) {
	err := newError("failed to do something")

	stackTracer, ok := err.(interface{ StackTrace() []uintptr })
	require.True(t, ok)

	stackTracer.StackTrace()[0] = 0
	require.NotZero(t, stackTracer.StackTrace()[0])
}

func TestTroubleError_Format(t *testing.T) {
	originalErr := errors.New("original error")

	t.Run("without stack trace", func(t *testing.T) {
		err := trouble.Wrapf(originalErr, "failed to do something")

		tcs := []struct {
			name string
			in   string
			want string
		}{
			{
				"v",
				"%v",
				"failed to do something: original error",
			},
			{
				"s",
				"%s",
				"failed to do something: original error",
			},
			{
				"q",
				"%q",
				`"failed to do something: original error"`,
			},
			{
				"s with width",
				"%-40s|",
				"failed to do something: original error  |",
			},
		}

		for _, tc := range tcs {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, fmt.Sprintf(tc.in, err))
			})
		}
	})

	t.Run("with stack trace", func(t *testing.T) {
		errCh := make(chan error)
		go func() {
			errCh <- newError("failed to do something in goroutine")
		}()
		goroutineErr := <-errCh

		tcs := []struct {
			name string
			in   error
			want string
		}{
			{
				"new",
				newError("failed to do something"),
				`failed to do something

stacktrace:
  failed to do something
  github.com/m0t0k1ch1-go/trouble_test.newError
  	trouble_error_test.go
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go`,
			},
			{
				"wrapped",
				trouble.Wrapf(newError("failed to do something"), "failed to do another thing"),
				`failed to do another thing: failed to do something

stacktrace:
  failed to do something
  github.com/m0t0k1ch1-go/trouble_test.newError
  	trouble_error_test.go
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go
  failed to do another thing
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  ... 1 more`,
			},
			{
				"wrapped without message",
				trouble.Wrapf(originalErr, ""),
				`original error

stacktrace:
  original error
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go`,
			},
			{
				"wrapped in another goroutine",
				trouble.Wrapf(goroutineErr, "failed to do another thing"),
				`failed to do another thing: failed to do something in goroutine

stacktrace:
  failed to do something in goroutine
  github.com/m0t0k1ch1-go/trouble_test.newError
  	trouble_error_test.go
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2.1
  	trouble_error_test.go
  failed to do another thing
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go`,
			},
			{
				"joined",
				trouble.Wrapf(trouble.Join(
					originalErr,
					fmt.Errorf("failed to do another thing: %w", newError("failed to do something")),
					trouble.Join(originalErr, originalErr),
				), "failed to do everything"),
				`failed to do everything: original error
failed to do another thing: failed to do something
original error
original error

stacktrace:
  joined errors
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go
  failed to do everything
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  ... 1 more
errors:
  [0] original error
  [1] failed to do another thing: failed to do something
    stacktrace:
      failed to do something
      github.com/m0t0k1ch1-go/trouble_test.newError
      	trouble_error_test.go
      github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
      	trouble_error_test.go
      ... 1 more
  [2] original error
      original error
    stacktrace:
      joined errors
      github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
      	trouble_error_test.go
      ... 1 more
    errors:
      [0] original error
      [1] original error`,
			},
			{
				"joined in another function",
				trouble.Wrapf(
					newJoinedError("failed to do something"),
					"failed to do everything",
				),
				`failed to do everything: failed to do something

stacktrace:
  joined errors
  github.com/m0t0k1ch1-go/trouble_test.newJoinedError
  	trouble_error_test.go
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go
  failed to do everything
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  ... 1 more
errors:
  [0] failed to do something
    stacktrace:
      failed to do something
      github.com/m0t0k1ch1-go/trouble_test.newJoinedError
      	trouble_error_test.go
      ... 2 more`,
			},
			{
				"joined with nil",
				trouble.Wrapf(multiError{nil, originalErr}, "failed to do everything"),
				`failed to do everything: multiple errors

stacktrace:
  failed to do everything
  github.com/m0t0k1ch1-go/trouble_test.TestTroubleError_Format.func2
  	trouble_error_test.go
  testing.tRunner
  	testing.go
errors:
  [0] original error`,
			},
		}

		for _, tc := range tcs {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, trimFileLines(fmt.Sprintf("%+v", tc.in)))
			})
		}
	})
}

func TestTroubleError_LogValue(t *testing.T) {
	originalErr := errors.New("original error")

	tcs := []struct {
		name string
		in   error
		want string
	}{
		{
			"new",
			newError("failed to do something"),
			`{
				"error": {
					"message": "failed to do something",
					"stacktrace": "failed to do something\ngithub.com/m0t0k1ch1-go/trouble_test.newError\n\ttrouble_error_test.go\ngithub.com/m0t0k1ch1-go/trouble_test.TestTroubleError_LogValue\n\ttrouble_error_test.go\ntesting.tRunner\n\ttesting.go"
				}
			}`,
		},
		{
			"joined",
			trouble.Join(originalErr, newError("failed to do something")),
			`{
				"error": {
					"message": "original error\nfailed to do something",
					"stacktrace": "joined errors\ngithub.com/m0t0k1ch1-go/trouble_test.TestTroubleError_LogValue\n\ttrouble_error_test.go\ntesting.tRunner\n\ttesting.go",
					"errors": [
						{
							"message": "original error"
						},
						{
							"message": "failed to do something",
							"stacktrace": "failed to do something\ngithub.com/m0t0k1ch1-go/trouble_test.newError\n\ttrouble_error_test.go\n... 2 more"
						}
					]
				}
			}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
				ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
					if len(groups) == 0 && attr.Key != "error" {
						return slog.Attr{}
					}

					return attr
				},
			}))

			logger.Error("failed", "error", tc.in)
			require.JSONEq(t, tc.want, trimFileLines(buf.String()))
		})
	}
}
