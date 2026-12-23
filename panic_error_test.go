package trouble_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestIsPanic(t *testing.T) {
	originalErr := errors.New("original error")
	panicErr := trouble.Recover(func() { panic("original value") })

	t.Run("pass nil error", func(t *testing.T) {
		require.False(t, trouble.IsPanic(nil))
	})

	t.Run("wrap non-panic error", func(t *testing.T) {
		require.False(t, trouble.IsPanic(trouble.Wrapf(originalErr, "failed to do something")))
	})

	t.Run("wrap panic error", func(t *testing.T) {
		require.True(t, trouble.IsPanic(trouble.Wrapf(
			fmt.Errorf("failed to do something: %w", panicErr),
			"failed to do another thing",
		)))
	})

	t.Run("wrap non-panic error and panic error", func(t *testing.T) {
		require.True(t, trouble.IsPanic(trouble.Join(originalErr, panicErr)))
	})
}
