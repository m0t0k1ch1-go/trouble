package trouble_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestNew(t *testing.T) {
	err := trouble.New("failed to do something")
	require.EqualError(t, err, "failed to do something")
	require.NoError(t, errors.Unwrap(err))
	require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestNew", topFunctionOf(t, err))
}

func TestErrorf(t *testing.T) {
	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("wrap no errors", func(t *testing.T) {
		err := trouble.Errorf("failed to do %s", "something")
		require.EqualError(t, err, "failed to do something")
		require.NoError(t, errors.Unwrap(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestErrorf.func1", topFunctionOf(t, err))
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := trouble.Errorf("failed to do %s: %w", "something", originalErr1)
		require.EqualError(t, err, "failed to do something: original error 1")
		require.ErrorIs(t, err, originalErr1)
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestErrorf.func2", topFunctionOf(t, err))
	})

	t.Run("wrap multiple errors", func(t *testing.T) {
		err := trouble.Errorf("failed to do %s: %w, %w", "something", originalErr1, originalErr2)
		require.EqualError(t, err, "failed to do something: original error 1, original error 2")
		require.ErrorIs(t, err, originalErr1)
		require.ErrorIs(t, err, originalErr2)
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestErrorf.func3", topFunctionOf(t, err))
	})
}

func TestWrap(t *testing.T) {
	originalErr := errors.New("original error")

	t.Run("wrap nil error", func(t *testing.T) {
		err := trouble.Wrap(nil)
		require.NoError(t, err)
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := trouble.Wrap(originalErr)
		require.EqualError(t, err, "original error")
		require.ErrorIs(t, err, originalErr)
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestWrap.func2", topFunctionOf(t, err))
	})

	t.Run("wrap typed error", func(t *testing.T) {
		err := trouble.Wrap(multiError{originalErr})
		require.EqualError(t, err, "multiple errors")

		wrappedErr, ok := errors.AsType[multiError](err)
		require.True(t, ok)
		require.Equal(t, multiError{originalErr}, wrappedErr)
	})
}

func TestWrapf(t *testing.T) {
	originalErr := errors.New("original error")

	t.Run("wrap nil error", func(t *testing.T) {
		err := trouble.Wrapf(nil, "failed to do %s", "something")
		require.NoError(t, err)
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := trouble.Wrapf(originalErr, "failed to do %s", "something")
		require.EqualError(t, err, "failed to do something: original error")
		require.ErrorIs(t, err, originalErr)
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestWrapf.func2", topFunctionOf(t, err))
	})
}

func TestJoin(t *testing.T) {
	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("wrap no errors", func(t *testing.T) {
		err := trouble.Join()
		require.NoError(t, err)
	})

	t.Run("wrap nil errors", func(t *testing.T) {
		err := trouble.Join(nil, nil)
		require.NoError(t, err)
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := trouble.Join(originalErr1)
		require.EqualError(t, err, "original error 1")
		require.ErrorIs(t, err, originalErr1)
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestJoin.func3", topFunctionOf(t, err))
	})

	t.Run("wrap multiple errors", func(t *testing.T) {
		err := trouble.Join(originalErr1, nil, originalErr2)
		require.EqualError(t, err, "original error 1\noriginal error 2")
		require.ErrorIs(t, err, originalErr1)
		require.ErrorIs(t, err, originalErr2)
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestJoin.func4", topFunctionOf(t, err))
	})
}

func TestRecover(t *testing.T) {
	originalErr := errors.New("original error")

	t.Run("do not panic", func(t *testing.T) {
		err := trouble.Recover(func() {})
		require.NoError(t, err)
	})

	t.Run("panic with error", func(t *testing.T) {
		err := trouble.Recover(func() { panic(originalErr) })
		require.EqualError(t, err, "panic: original error")
		require.ErrorIs(t, err, originalErr)
		require.True(t, trouble.IsPanic(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestRecover.func2.1", topFunctionOf(t, err))
	})

	t.Run("panic with non-error value", func(t *testing.T) {
		err := trouble.Recover(func() { panic("original value") })
		require.EqualError(t, err, "panic: original value")
		require.True(t, trouble.IsPanic(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestRecover.func3.1", topFunctionOf(t, err))
	})
}

func TestWith(t *testing.T) {
	err := trouble.With("key", "value").New("failed to do something")
	require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
}
