package trouble_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestIsPanic(t *testing.T) {
	nonPanicErr := errors.New("original error")
	panicErr := trouble.Recover(func() { panic("original value") })

	tcs := []struct {
		name string
		in   error
		want bool
	}{
		{
			"nil error",
			nil,
			false,
		},
		{
			"non-panic error",
			trouble.Wrapf(nonPanicErr, "failed to do something"),
			false,
		},
		{
			"wrapped panic error",
			trouble.Wrapf(
				fmt.Errorf("failed to do something: %w", panicErr),
				"failed to do another thing",
			),
			true,
		},
		{
			"joined panic error",
			trouble.Join(nonPanicErr, panicErr),
			true,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, trouble.IsPanic(tc.in))
		})
	}
}
