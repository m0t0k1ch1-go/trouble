package trouble

import (
	"errors"
	"fmt"
	"slices"
)

// Builder builds errors that have attributes.
// The zero value is ready to use and has no attributes.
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

// Wrap is like the [Wrap] function but returns an error that has the attributes of b.
func (b Builder) Wrap(err error) error {
	return b.wrap(err)
}

// Wrapf is like the [Wrapf] function but returns an error that has the attributes of b.
func (b Builder) Wrapf(err error, format string, args ...any) error {
	return b.wrapf(err, format, args...)
}

// Join is like the [Join] function but returns an error that has the attributes of b.
func (b Builder) Join(errs ...error) error {
	return b.join(errs...)
}

// Recover is like the [Recover] function but returns an error that has the attributes of b.
func (b Builder) Recover(f func()) error {
	return b.recover(f)
}

// a generic method must be declared after Errorf and Wrapf; otherwise, go vet (as of Go 1.27) may not check calls to Errorf and Wrapf in other packages

// With returns a new [Builder] that has the attributes of b and an attribute with the given key and value.
// It keeps both attributes if b already has an attribute with the given key.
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

func (b Builder) wrap(err error) error {
	if err == nil {
		return nil
	}

	return newStructuredError("", err, b.attrs)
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

func (b Builder) recover(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = newStructuredError("", newPanicError(r), b.attrs)
		}
	}()

	f()

	return nil
}
