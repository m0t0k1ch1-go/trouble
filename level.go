package trouble

import (
	"slices"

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
// It returns the most severe level in the error tree of err, or [LevelError] if no level is specified in the tree.
func LevelOf(err error) Level {
	switch {
	case hasTag(err, tagPanic):
		return LevelPanic
	case hasTag(err, tagWarning):
		return LevelWarning
	default:
		return LevelError
	}
}

func hasTag(err error, tag string) bool {
	if oopsErr, ok := err.(oops.OopsError); ok && oopsErr.HasTag(tag) {
		return true
	}

	switch err := err.(type) {
	case interface{ Unwrap() error }:
		return hasTag(err.Unwrap(), tag)
	case interface{ Unwrap() []error }:
		return slices.ContainsFunc(err.Unwrap(), func(e error) bool {
			return hasTag(e, tag)
		})
	default:
		return false
	}
}
