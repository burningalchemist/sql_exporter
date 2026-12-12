package errors

import (
	"errors"
	"testing"
)

func TestWrapfAddsPrefixToPlainError(t *testing.T) {
	cause := errors.New("invalid value")
	err := Wrapf("query=q", cause, "scanning column %q failed", "count")
	if got, want := err.Error(), `[query=q] scanning column "count" failed: invalid value`; got != want {
		t.Errorf("Wrapf error = %q, want %q", got, want)
	}
	if !errors.Is(err, cause) {
		t.Errorf("Wrapf error does not unwrap to original cause: %v", err)
	}
}
