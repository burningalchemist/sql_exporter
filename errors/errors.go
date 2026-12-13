// Package errors provides a WithContext error type that can be used to associate an error with a logging context string (e.g. `job="foo", instance="bar"`).
package errors

import (
	"fmt"
)

// WithContext is an error associated with a logging context string (e.g. `job="foo", instance="bar"`). It is formatted
// as:
//
//	fmt.Sprintf("[%s] %s", Context(), RawError())
type WithContext interface {
	error

	Context() string
	RawError() error
	Unwrap() error
}

// withContext implements WithContext.
type withContext struct {
	context string
	err     error
}

// New creates a new WithContext.
func New(context string, err string) WithContext {
	return &withContext{context, fmt.Errorf("%s", err)}
}

// Errorf formats according to a format specifier and returns a new WithContext.
func Errorf(context, format string, a ...any) WithContext {
	return &withContext{context, fmt.Errorf(format, a...)}
}

// Wrap returns a WithContext wrapping err. If err is nil, it returns nil. If err is a WithContext, it is returned
// unchanged.
func Wrap(context string, err error) WithContext {
	if err == nil {
		return nil
	}
	if w, ok := err.(WithContext); ok { //nolint:errorlint // preserve outer wrapped error messages
		return w
	}
	return &withContext{context, err}
}

// Wrapf returns a WithContext that prepends a formatted message to err.Error(). If err is nil, it returns nil. If err
// is a WithContext, the returned WithContext will have the message prepended but the same context as err (presumed to
// be more specific).
func Wrapf(context string, err error, format string, a ...any) WithContext {
	if err == nil {
		return nil
	}
	prefix := format
	if len(a) > 0 {
		prefix = fmt.Sprintf(format, a...)
	}
	if w, ok := err.(WithContext); ok { //nolint:errorlint // preserve outer wrapped error messages
		return &withContext{w.Context(), fmt.Errorf("%s: %w", prefix, w.RawError())}
	}
	return &withContext{context, fmt.Errorf("%s: %w", prefix, err)}
}

// Error implements error.
func (w *withContext) Error() string {
	if len(w.context) == 0 {
		return w.err.Error()
	}
	return "[" + w.context + "] " + w.err.Error()
}

// Context implements WithContext.
func (w *withContext) Context() string {
	return w.context
}

// RawError implements WithContext.
func (w *withContext) RawError() error {
	return w.err
}

// Unwrap implements WithContext.
func (w *withContext) Unwrap() error {
	return fmt.Errorf("[%s] %w", w.context, w.err)
}
