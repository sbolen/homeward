package app

import "fmt"

// appError is an error that is safe and useful to show in the web interface.
type appError struct {
	Status  int
	Message string
}

func (e *appError) Error() string { return e.Message }

func errBadRequest(format string, args ...any) error {
	return &appError{Status: 400, Message: fmt.Sprintf(format, args...)}
}

func errConflict(format string, args ...any) error {
	return &appError{Status: 409, Message: fmt.Sprintf(format, args...)}
}

func errNotFound(format string, args ...any) error {
	return &appError{Status: 404, Message: fmt.Sprintf(format, args...)}
}
