package trouble_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestBuilder(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		var b trouble.Builder

		{
			err := b.New("failed to do something")
			require.EqualError(t, err, "failed to do something")
			require.Empty(t, attributesOf(err))
		}
		{
			err := b.With("key", "value").New("failed to do something")
			require.EqualError(t, err, "failed to do something")
			require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		}
	})

	t.Run("no aliasing", func(t *testing.T) {
		b := trouble.With("key1", "value1").With("key2", "value2").With("key3", "value3")
		b1 := b.With("key4", "value4")
		b2 := b.With("key5", "value5")

		require.Equal(t, []attribute{
			{"key1", "value1"},
			{"key2", "value2"},
			{"key3", "value3"},
		}, attributesOf(b.New("failed to do something")))
		require.Equal(t, []attribute{
			{"key1", "value1"},
			{"key2", "value2"},
			{"key3", "value3"},
			{"key4", "value4"},
		}, attributesOf(b1.New("failed to do something")))
		require.Equal(t, []attribute{
			{"key1", "value1"},
			{"key2", "value2"},
			{"key3", "value3"},
			{"key5", "value5"},
		}, attributesOf(b2.New("failed to do something")))
	})
}

func TestBuilder_New(t *testing.T) {
	b := trouble.With("key", "value")

	err := b.New("failed to do something")
	require.EqualError(t, err, "failed to do something")
	require.NoError(t, errors.Unwrap(err))
	require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
	require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_New", topFunctionOf(t, err))
}

func TestBuilder_Errorf(t *testing.T) {
	b := trouble.With("key", "value")

	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("wrap no errors", func(t *testing.T) {
		err := b.Errorf("failed to do %s", "something")
		require.EqualError(t, err, "failed to do something")
		require.NoError(t, errors.Unwrap(err))
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Errorf.func1", topFunctionOf(t, err))
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := b.Errorf("failed to do %s: %w", "something", originalErr1)
		require.EqualError(t, err, "failed to do something: original error 1")
		require.ErrorIs(t, err, originalErr1)
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Errorf.func2", topFunctionOf(t, err))
	})

	t.Run("wrap multiple errors", func(t *testing.T) {
		err := b.Errorf("failed to do %s: %w, %w", "something", originalErr1, originalErr2)
		require.EqualError(t, err, "failed to do something: original error 1, original error 2")
		require.ErrorIs(t, err, originalErr1)
		require.ErrorIs(t, err, originalErr2)
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Errorf.func3", topFunctionOf(t, err))
	})
}

func TestBuilder_Wrap(t *testing.T) {
	b := trouble.With("key", "value")

	originalErr := errors.New("original error")

	t.Run("wrap nil error", func(t *testing.T) {
		err := b.Wrap(nil)
		require.NoError(t, err)
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := b.Wrap(originalErr)
		require.EqualError(t, err, "original error")
		require.ErrorIs(t, err, originalErr)
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Wrap.func2", topFunctionOf(t, err))
	})

	t.Run("wrap typed error", func(t *testing.T) {
		err := b.Wrap(multiError{originalErr})
		require.EqualError(t, err, "multiple errors")

		wrappedErr, ok := errors.AsType[multiError](err)
		require.True(t, ok)
		require.Equal(t, multiError{originalErr}, wrappedErr)
	})
}

func TestBuilder_Wrapf(t *testing.T) {
	b := trouble.With("key", "value")

	originalErr := errors.New("original error")

	t.Run("wrap nil error", func(t *testing.T) {
		err := b.Wrapf(nil, "failed to do %s", "something")
		require.NoError(t, err)
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := b.Wrapf(originalErr, "failed to do %s", "something")
		require.EqualError(t, err, "failed to do something: original error")
		require.ErrorIs(t, err, originalErr)
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Wrapf.func2", topFunctionOf(t, err))
	})
}

func TestBuilder_Join(t *testing.T) {
	b := trouble.With("key", "value")

	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("wrap no errors", func(t *testing.T) {
		err := b.Join()
		require.NoError(t, err)
	})

	t.Run("wrap nil errors", func(t *testing.T) {
		err := b.Join(nil, nil)
		require.NoError(t, err)
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := b.Join(originalErr1)
		require.EqualError(t, err, "original error 1")
		require.ErrorIs(t, err, originalErr1)
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Join.func3", topFunctionOf(t, err))
	})

	t.Run("wrap multiple errors", func(t *testing.T) {
		err := b.Join(originalErr1, nil, originalErr2)
		require.EqualError(t, err, "original error 1\noriginal error 2")
		require.ErrorIs(t, err, originalErr1)
		require.ErrorIs(t, err, originalErr2)
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Join.func4", topFunctionOf(t, err))
	})
}

func TestBuilder_Recover(t *testing.T) {
	b := trouble.With("key", "value")

	originalErr := errors.New("original error")

	t.Run("do not panic", func(t *testing.T) {
		err := b.Recover(func() {})
		require.NoError(t, err)
	})

	t.Run("panic with error", func(t *testing.T) {
		err := b.Recover(func() { panic(originalErr) })
		require.EqualError(t, err, "panic: original error")
		require.ErrorIs(t, err, originalErr)
		require.True(t, trouble.IsPanic(err))
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Recover.func2.1", topFunctionOf(t, err))
	})

	t.Run("panic with non-error value", func(t *testing.T) {
		err := b.Recover(func() { panic("original value") })
		require.EqualError(t, err, "panic: original value")
		require.True(t, trouble.IsPanic(err))
		require.Equal(t, []attribute{{"key", "value"}}, attributesOf(err))
		require.Equal(t, "github.com/m0t0k1ch1-go/trouble_test.TestBuilder_Recover.func3.1", topFunctionOf(t, err))
	})
}

func TestBuilder_With(t *testing.T) {
	t.Run("add different key", func(t *testing.T) {
		err := trouble.With("key1", "value1").With("key2", "value2").New("failed to do something")
		require.Equal(t, []attribute{
			{"key1", "value1"},
			{"key2", "value2"},
		}, attributesOf(err))
	})

	t.Run("add same key", func(t *testing.T) {
		err := trouble.With("key", "value1").With("key", "value2").New("failed to do something")
		require.Equal(t, []attribute{
			{"key", "value1"},
			{"key", "value2"},
		}, attributesOf(err))
	})
}
