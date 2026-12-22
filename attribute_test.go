package trouble_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

type attribute struct {
	key   string
	value any
}

func TestAttributesOf(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		require.Empty(t, attributesOf(nil))
	})

	t.Run("wrap no errors", func(t *testing.T) {
		err := trouble.With("key1", "value1").With("key2", 2).New("failed to do something")
		require.Equal(t, []attribute{
			{"key1", "value1"},
			{"key2", 2},
		}, attributesOf(err))
	})

	t.Run("wrap one error", func(t *testing.T) {
		err := trouble.With("key", "inner value").New("failed to do something")
		err = fmt.Errorf("failed to do another thing: %w", err)
		err = trouble.With("key", "outer value").Wrapf(err, "failed to do everything")
		require.Equal(t, []attribute{
			{"key", "outer value"},
			{"key", "inner value"},
		}, attributesOf(err))
	})

	t.Run("wrap multiple errors", func(t *testing.T) {
		err := trouble.With("key", "outer value").Join(
			trouble.With("key", "inner value 1").Wrapf(
				trouble.With("key", "innermost value").New("failed to do something"),
				"failed to do another thing",
			),
			errors.New("original error"),
			trouble.With("key", "inner value 2").New("failed to do something"),
		)
		require.Equal(t, []attribute{
			{"key", "outer value"},
			{"key", "inner value 1"},
			{"key", "innermost value"},
			{"key", "inner value 2"},
		}, attributesOf(err))
	})

	t.Run("early break", func(t *testing.T) {
		err := trouble.With("key1", "value1").With("key2", "value2").New("failed to do something")

		attrs := []attribute{}
		for key, value := range trouble.AttributesOf(err) {
			attrs = append(attrs, attribute{key, value})

			break
		}

		require.Equal(t, []attribute{
			{"key1", "value1"},
		}, attrs)
	})
}

func attributesOf(err error) []attribute {
	attrs := []attribute{}
	for key, value := range trouble.AttributesOf(err) {
		attrs = append(attrs, attribute{key, value})
	}

	return attrs
}
