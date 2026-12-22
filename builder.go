package trouble

import (
	"slices"
)

// Builder builds errors that have attributes.
type Builder struct {
	attrs []attribute
}

// New is like the [New] function but returns an error that has the attributes of b.
func (b Builder) New(msg string) error {
	return newWith(b.attrs, msg)
}

// Errorf is like the [Errorf] function but returns an error that has the attributes of b.
func (b Builder) Errorf(format string, args ...any) error {
	return errorfWith(b.attrs, format, args...)
}

// Wrapf is like the [Wrapf] function but returns an error that has the attributes of b.
func (b Builder) Wrapf(err error, format string, args ...any) error {
	return wrapfWith(b.attrs, err, format, args...)
}

// Join is like the [Join] function but returns an error that has the attributes of b.
func (b Builder) Join(errs ...error) error {
	return joinWith(b.attrs, errs...)
}

// generic methods must come last; otherwise, go vet (as of Go 1.27) misses invalid calls to Errorf and Wrapf in other packages

// With returns a new [Builder] that has the attributes of b and an attribute with the given key and value.
// It keeps the attributes of b even if they have the same key.
func (b Builder) With[T AttributeValue](key string, value T) Builder {
	return Builder{
		attrs: slices.Concat(b.attrs, []attribute{{key, value}}),
	}
}
