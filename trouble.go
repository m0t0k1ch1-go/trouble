package trouble

// New returns a new error with the given message.
// It captures the stack trace of the caller.
func New(msg string) error {
	return Builder{}.new(msg)
}

// Errorf returns a new error with a message formatted according to the given format specifier.
// It captures the stack trace of the caller.
// It supports %w, as in [fmt.Errorf].
func Errorf(format string, args ...any) error {
	return Builder{}.errorf(format, args...)
}

// Wrap returns a new error that wraps err without adding a message.
// It captures the stack trace of the caller.
// It returns nil if err is nil.
func Wrap(err error) error {
	return Builder{}.wrap(err)
}

// Wrapf returns a new error that wraps err with a message formatted according to the given format specifier.
// It captures the stack trace of the caller.
// It returns nil if err is nil.
func Wrapf(err error, format string, args ...any) error {
	return Builder{}.wrapf(err, format, args...)
}

// Join returns a new error that wraps the non-nil errors in errs.
// It captures the stack trace of the caller.
// It returns nil if every error in errs is nil.
func Join(errs ...error) error {
	return Builder{}.join(errs...)
}

// Recover calls f and, if f panics, returns a new error that describes the panic.
// It captures the stack trace of the panic.
// It wraps the panic value if the value is an error.
// It returns nil if f does not panic.
func Recover(f func()) error {
	return Builder{}.recover(f)
}

// With returns a new [Builder] that has an attribute with the given key and value.
func With[T AttributeValue](key string, value T) Builder {
	return Builder{}.With(key, value)
}
