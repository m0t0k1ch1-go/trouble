package trouble_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

type namedFloat32 float32

type attribute struct {
	key   string
	value any
}

func attributesOf(err error) []attribute {
	attrs := []attribute{}

	for key, value := range trouble.AttributesOf(err) {
		attrs = append(attrs, attribute{key, value})
	}

	return attrs
}

var (
	_ error                         = multiError{}
	_ interface{ Unwrap() []error } = multiError{}
)

type multiError []error

func (e multiError) Error() string {
	return "multiple errors"
}

func (e multiError) Unwrap() []error {
	return e
}

func stackTraceOf(t *testing.T, err error) []uintptr {
	t.Helper()

	stackTracer, ok := err.(interface{ StackTrace() []uintptr })
	require.True(t, ok)

	return stackTracer.StackTrace()
}

func topFunctionOf(t *testing.T, err error) string {
	t.Helper()

	frame, _ := runtime.CallersFrames(stackTraceOf(t, err)).Next()

	return frame.Function
}

func wrapError(err error, msg string) error {
	return trouble.Wrapf(err, "%s", msg)
}
