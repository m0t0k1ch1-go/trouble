package trouble_test

import (
	"errors"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestNew(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		err := trouble.New("failed to do something")
		require.EqualError(t, err, "failed to do something")
		require.NoError(t, errors.Unwrap(err))
	})

	t.Run("stack trace", func(t *testing.T) {
		err := trouble.New("failed to do something")
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestNew.func2", topFunctionOf(t, err))
	})

	t.Run("identity", func(t *testing.T) {
		err := trouble.New("failed to do something")
		require.ErrorIs(t, trouble.Wrapf(err, "failed to do another thing"), err)
		require.NotErrorIs(t, trouble.New("failed to do something"), err)
	})
}

func TestErrorf(t *testing.T) {
	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("no wrapped errors", func(t *testing.T) {
		err := trouble.Errorf("failed to do %s", "something")
		require.EqualError(t, err, "failed to do something")
		require.NoError(t, errors.Unwrap(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestErrorf.func1", topFunctionOf(t, err))
	})

	t.Run("one wrapped error", func(t *testing.T) {
		err := trouble.Errorf("failed to do %s: %w", "something", originalErr1)
		require.ErrorIs(t, err, originalErr1)
		require.EqualError(t, err, "failed to do something: original error 1")
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestErrorf.func2", topFunctionOf(t, err))
	})

	t.Run("multiple wrapped errors", func(t *testing.T) {
		err := trouble.Errorf("failed to do %s: %w, %w", "something", originalErr1, originalErr2)
		require.ErrorIs(t, err, originalErr1)
		require.ErrorIs(t, err, originalErr2)
		require.EqualError(t, err, "failed to do something: original error 1, original error 2")
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestErrorf.func3", topFunctionOf(t, err))
	})
}

func TestWrapf(t *testing.T) {
	originalErr := errors.New("original error")

	t.Run("nil error", func(t *testing.T) {
		err := trouble.Wrapf(nil, "failed to do %s", "something")
		require.NoError(t, err)
	})

	t.Run("non-nil error", func(t *testing.T) {
		err := trouble.Wrapf(originalErr, "failed to do %s", "something")
		require.ErrorIs(t, err, originalErr)
		require.EqualError(t, err, "failed to do something: original error")
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestWrapf.func2", topFunctionOf(t, err))
	})
}

func TestJoin(t *testing.T) {
	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("no errors", func(t *testing.T) {
		err := trouble.Join()
		require.NoError(t, err)
	})

	t.Run("nil errors", func(t *testing.T) {
		err := trouble.Join(nil, nil)
		require.NoError(t, err)
	})

	t.Run("non-nil errors", func(t *testing.T) {
		err := trouble.Join(originalErr1, nil, originalErr2)
		require.ErrorIs(t, err, originalErr1)
		require.ErrorIs(t, err, originalErr2)
		require.EqualError(t, err, "original error 1\noriginal error 2")
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestJoin.func3", topFunctionOf(t, err))
	})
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
