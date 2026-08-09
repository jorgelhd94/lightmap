package app

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
	ErrValidation = errors.New("validation failed")
)

type NotFoundError struct {
	Resource string
	ID       string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s %q not found", e.Resource, e.ID)
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

func notFound(resource, id string) error {
	return &NotFoundError{Resource: resource, ID: id}
}

// ErrFlowNotFound is the expected answer for a flow that is gone, not a failure.
var ErrFlowNotFound = errors.New("flow not found")

// ErrProcessNotFound is the expected answer for a lifecycle that is gone.
var ErrProcessNotFound = errors.New("process not found")
