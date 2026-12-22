package trouble_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func stackTraceOf(t *testing.T, err error) []uintptr {
	t.Helper()

	stackTracer, ok := err.(interface{ StackTrace() []uintptr })
	require.True(t, ok)

	return stackTracer.StackTrace()
}

func TestStructuredError_StackTrace(t *testing.T) {
	t.Run("success: no aliasing", func(t *testing.T) {
		err := trouble.New("failed to do something")
		pcs := stackTraceOf(t, err)
		require.NotZero(t, pcs[0])

		pcs[0] = 0
		require.NotZero(t, stackTraceOf(t, err)[0])
	})
}
