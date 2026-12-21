package trouble

import (
	"github.com/samber/oops"
)

const (
	tagWarning = "warning"
	tagPanic   = "panic"
)

// Level represents the severity of an error.
// The higher the level, the more severe the error.
type Level int

// Levels, in ascending order of severity.
// [LevelError] is used when no level is specified.
const (
	LevelWarning Level = -4
	LevelError   Level = 0
	LevelPanic   Level = 4
)

// LevelOf returns the [Level] of err.
// It returns the most severe level in the error chain of err, or [LevelError] if no level is specified in the chain.
func LevelOf(err error) Level {
	oopsErr, ok := oops.AsOops(err)
	if !ok {
		return LevelError
	}

	switch {
	case oopsErr.HasTag(tagPanic):
		return LevelPanic
	case oopsErr.HasTag(tagWarning):
		return LevelWarning
	default:
		return LevelError
	}
}
