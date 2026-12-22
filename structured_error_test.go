package trouble_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestStructuredError_StackTrace(t *testing.T) {
	err := trouble.New("failed to do something")

	stackTracer, ok := err.(interface{ StackTrace() []uintptr })
	require.True(t, ok)

	stackTracer.StackTrace()[0] = 0
	require.NotZero(t, stackTracer.StackTrace()[0])
}
