package trouble

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"iter"
	"math"
	"reflect"
)

// AttributeValue is a constraint that permits any type whose underlying type is a string, integer, floating-point number, or boolean.
type AttributeValue interface {
	~string |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~bool
}

var (
	_ fmt.Stringer     = attribute{}
	_ json.MarshalerTo = attribute{}
)

type attribute struct {
	key   string
	value any
}

func (a attribute) String() string {
	return fmt.Sprintf("%s: %v", a.key, a.value)
}

func (a attribute) MarshalJSONTo(enc *jsontext.Encoder) error {
	// encoding/json cannot marshal NaN and infinities
	if v := reflect.ValueOf(a.value); v.CanFloat() {
		if f := v.Float(); math.IsNaN(f) || math.IsInf(f, 0) {
			return json.MarshalEncode(enc, map[string]any{a.key: fmt.Sprint(f)})
		}
	}

	return json.MarshalEncode(enc, map[string]any{a.key: a.value})
}

// AttributesOf returns an iterator over the attributes of every error in err's tree.
// It visits the errors in the same order as [errors.Is], so the attributes of an error come before those of the errors that it wraps.
// It yields the attributes of each error in the order in which they were added.
// It does not merge attributes, so the same key may appear more than once.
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
