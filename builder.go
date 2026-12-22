package trouble

import (
	"errors"
	"fmt"
	"slices"
)

// Builder builds errors that have attributes.
type Builder struct {
	attrs []attribute
}

// New is like the [New] function but returns an error that has the attributes of b.
func (b Builder) New(msg string) error {
	return b.new(msg)
}

// Errorf is like the [Errorf] function but returns an error that has the attributes of b.
func (b Builder) Errorf(format string, args ...any) error {
	return b.errorf(format, args...)
}

// Wrapf is like the [Wrapf] function but returns an error that has the attributes of b.
func (b Builder) Wrapf(err error, format string, args ...any) error {
	return b.wrapf(err, format, args...)
}

// Join is like the [Join] function but returns an error that has the attributes of b.
func (b Builder) Join(errs ...error) error {
	return b.join(errs...)
}

// generic methods must come after Errorf and Wrapf; otherwise, go vet (as of Go 1.27) misses invalid calls to them in other packages

// With returns a new [Builder] that has the attributes of b and an attribute with the given key and value.
// It keeps the attributes of b even if they have the same key.
func (b Builder) With[T AttributeValue](key string, value T) Builder {
	return Builder{
		attrs: slices.Concat(b.attrs, []attribute{{key, value}}),
	}
}

func (b Builder) new(msg string) error {
	return newStructuredError(msg, nil, b.attrs)
}

func (b Builder) errorf(format string, args ...any) error {
	err := fmt.Errorf(format, args...)

	switch err.(type) {
	case interface{ Unwrap() error }, interface{ Unwrap() []error }:
		return newStructuredError("", err, b.attrs)
	default:
		return newStructuredError(err.Error(), nil, b.attrs)
	}
}

func (b Builder) wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	return newStructuredError(fmt.Sprintf(format, args...), err, b.attrs)
}

func (b Builder) join(errs ...error) error {
	err := errors.Join(errs...)
	if err == nil {
		return nil
	}

	return newStructuredError("", err, b.attrs)
}
