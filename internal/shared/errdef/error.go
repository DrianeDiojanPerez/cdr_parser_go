package errdef

import "errors"

const (
	CodeUnavailable = 1008
	CodeUnknown     = 2000
)

type Error struct {
	Code    int
	Message string
	Cause   error
}

func New(code int, message string) *Error {
	return &Error{Code: code, Message: message}
}

// NewUnavailable is for something the work depends on that cannot be used
// right now. The caller can try this one again, which is what sets it apart
// from an unknown error.
func NewUnavailable(message string) *Error {
	return New(CodeUnavailable, message)
}

func NewUnknown(message string) *Error {
	return New(CodeUnknown, message)
}

// The cause is printed too. This program has no outside caller to hide it
// from, and the people who get the mail need it to fix the problem.
func (e *Error) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}

	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func (e *Error) WithCause(err error) *Error {
	if err != nil {
		e.Cause = err
	}

	return e
}

func IsUnavailable(err error) bool {
	var known *Error

	return errors.As(err, &known) && known.Code == CodeUnavailable
}
