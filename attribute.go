package trouble

import (
	"cmp"
	"iter"
)

// AttributeValue is a constraint that permits any type whose underlying type is a string, integer, floating-point number, or boolean.
type AttributeValue interface {
	cmp.Ordered | ~bool
}

type attribute struct {
	key   string
	value any
}

// AttributesOf returns an iterator over the attributes of every error in err's tree.
// It visits the errors in the same order as [errors.Is].
// It yields every attribute, so the same key may appear more than once.
func AttributesOf(err error) iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		for _, err := range flatten(err) {
			structuredErr, ok := err.(*structuredError)
			if !ok {
				continue
			}

			for _, attr := range structuredErr.attrs {
				if !yield(attr.key, attr.value) {
					return
				}
			}
		}
	}
}

func flatten(err error) []error {
	if err == nil {
		return nil
	}

	errs := []error{err}

	switch err := err.(type) {
	case interface{ Unwrap() error }:
		errs = append(errs, flatten(err.Unwrap())...)
	case interface{ Unwrap() []error }:
		for _, wrappedErr := range err.Unwrap() {
			errs = append(errs, flatten(wrappedErr)...)
		}
	}

	return errs
}
