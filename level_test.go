package trouble_test

import (
	"errors"
	"testing"

	"github.com/samber/oops"
	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestLevelOf(t *testing.T) {
	originalErr := errors.New("original error")

	tcs := []struct {
		name string
		in   error
		want trouble.Level
	}{
		{
			"non-trouble error",
			originalErr,
			trouble.LevelError,
		},
		{
			"warning",
			oops.Tags("warning").Wrapf(originalErr, "failed to do something"),
			trouble.LevelWarning,
		},
		{
			"error",
			oops.Wrapf(originalErr, "failed to do something"),
			trouble.LevelError,
		},
		{
			"panic",
			oops.Tags("panic").Wrapf(originalErr, "failed to do something"),
			trouble.LevelPanic,
		},
		{
			"warning wrapped without level",
			oops.Wrapf(oops.Tags("warning").Wrapf(originalErr, "failed to do something"), "failed to do something else"),
			trouble.LevelWarning,
		},
		{
			"warning wrapped with level panic",
			oops.Tags("panic").Wrapf(oops.Tags("warning").Wrapf(originalErr, "failed to do something"), "failed to do something else"),
			trouble.LevelPanic,
		},
		{
			"panic wrapped without level",
			oops.Wrapf(oops.Tags("panic").Wrapf(originalErr, "failed to do something"), "failed to do something else"),
			trouble.LevelPanic,
		},
		{
			"panic wrapped with level warning",
			oops.Tags("warning").Wrapf(oops.Tags("panic").Wrapf(originalErr, "failed to do something"), "failed to do something else"),
			trouble.LevelPanic,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, trouble.LevelOf(tc.in))
		})
	}
}
