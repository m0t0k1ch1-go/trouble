package trouble_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestStructuredError(t *testing.T) {
	t.Run("identity", func(t *testing.T) {
		err := trouble.New("failed to do something")

		require.ErrorIs(t, trouble.Wrapf(err, "failed to do another thing"), err)
		require.NotErrorIs(t, trouble.New("failed to do something"), err)
	})
}

func TestStructuredError_StackTrace(t *testing.T) {
	t.Run("no aliasing", func(t *testing.T) {
		err := trouble.New("failed to do something")

		pcs := stackTraceOf(t, err)
		require.NotZero(t, pcs[0])

		pcs[0] = 0

		require.NotZero(t, stackTraceOf(t, err)[0])
	})
}
