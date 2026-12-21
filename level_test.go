package trouble_test

import (
	"errors"
	"fmt"
	"testing"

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
			"warning",
			trouble.NewLeveledError(originalErr, trouble.LevelWarning),
			trouble.LevelWarning,
		},
		{
			"error",
			originalErr,
			trouble.LevelError,
		},
		{
			"panic",
			trouble.NewLeveledError(originalErr, trouble.LevelPanic),
			trouble.LevelPanic,
		},
		{
			"warning wrapped without level",
			fmt.Errorf("failed to do something: %w", trouble.NewLeveledError(originalErr, trouble.LevelWarning)),
			trouble.LevelWarning,
		},
		{
			"warning wrapped with level panic",
			trouble.NewLeveledError(fmt.Errorf("failed to do something: %w", trouble.NewLeveledError(originalErr, trouble.LevelWarning)), trouble.LevelPanic),
			trouble.LevelPanic,
		},
		{
			"panic wrapped without level",
			fmt.Errorf("failed to do something: %w", trouble.NewLeveledError(originalErr, trouble.LevelPanic)),
			trouble.LevelPanic,
		},
		{
			"panic wrapped with level warning",
			trouble.NewLeveledError(fmt.Errorf("failed to do something: %w", trouble.NewLeveledError(originalErr, trouble.LevelPanic)), trouble.LevelWarning),
			trouble.LevelPanic,
		},
		{
			"warning joined with warning",
			errors.Join(trouble.NewLeveledError(originalErr, trouble.LevelWarning), trouble.NewLeveledError(originalErr, trouble.LevelWarning)),
			trouble.LevelWarning,
		},
		{
			"warning joined with error wrapped without level",
			fmt.Errorf("failed to do something: %w", errors.Join(trouble.NewLeveledError(originalErr, trouble.LevelWarning), originalErr)),
			trouble.LevelError,
		},
		{
			"warning joined with panic",
			errors.Join(trouble.NewLeveledError(originalErr, trouble.LevelWarning), trouble.NewLeveledError(originalErr, trouble.LevelPanic)),
			trouble.LevelPanic,
		},
		{
			"error joined with warning",
			errors.Join(originalErr, trouble.NewLeveledError(originalErr, trouble.LevelWarning)),
			trouble.LevelError,
		},
		{
			"error joined with warning wrapped with level warning",
			trouble.NewLeveledError(fmt.Errorf("failed to do something: %w", errors.Join(originalErr, trouble.NewLeveledError(originalErr, trouble.LevelWarning))), trouble.LevelWarning),
			trouble.LevelWarning,
		},
		{
			"error joined with panic",
			errors.Join(originalErr, trouble.NewLeveledError(originalErr, trouble.LevelPanic)),
			trouble.LevelPanic,
		},
		{
			"error joined with panic wrapped without level",
			fmt.Errorf("failed to do something: %w", errors.Join(originalErr, trouble.NewLeveledError(originalErr, trouble.LevelPanic))),
			trouble.LevelPanic,
		},
		{
			"panic joined with warning",
			errors.Join(trouble.NewLeveledError(originalErr, trouble.LevelPanic), trouble.NewLeveledError(originalErr, trouble.LevelWarning)),
			trouble.LevelPanic,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, trouble.LevelOf(tc.in))
		})
	}
}
