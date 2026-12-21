package trouble

import (
	"slices"
)

var (
	_ error = &leveledError{}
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

type leveledError struct {
	error
	level Level
}

func newLeveledError(err error, level Level) error {
	return &leveledError{
		error: err,
		level: level,
	}
}

func (e *leveledError) Unwrap() error {
	return e.error
}

// LevelOf returns the [Level] of err.
// It returns the most severe level in the error chain of err, or [LevelError] if no level is specified in the chain.
// If the chain branches, as with [errors.Join], it returns the most severe level among the branches.
func LevelOf(err error) Level {
	return levelOf(err, nil)
}

func levelOf(err error, levels []Level) Level {
	if leveledErr, ok := err.(*leveledError); ok {
		levels = append(levels, leveledErr.level)
	}

	var errs []error
	switch err := err.(type) {
	case interface{ Unwrap() error }:
		errs = []error{err.Unwrap()}
	case interface{ Unwrap() []error }:
		errs = err.Unwrap()
	}

	if len(errs) == 0 {
		if len(levels) == 0 {
			return LevelError
		}

		return slices.Max(levels)
	}

	level := levelOf(errs[0], levels)
	for _, e := range errs[1:] {
		level = max(level, levelOf(e, levels))
	}

	return level
}
