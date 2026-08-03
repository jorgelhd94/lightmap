package plan

import (
	"errors"
	"strings"
)

var (
	ErrCycle            = errors.New("steps form a cycle")
	ErrNotFound         = errors.New("not found")
	ErrInvalidStatus    = errors.New("invalid status")
	ErrTransitionDenied = errors.New("status transition not allowed")
	ErrNotEditable      = errors.New("plan is not editable in its current status")
	ErrArchived         = errors.New("plan is archived")
	ErrNotArchived      = errors.New("plan must be archived before it can be deleted")
	ErrValidation       = errors.New("invalid input")
)

type FieldError struct {
	Field   string
	Message string
	cause   error
}

func newFieldError(field, message string, cause error) *FieldError {
	return &FieldError{Field: field, Message: message, cause: cause}
}

func (e *FieldError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

func (e *FieldError) Unwrap() error { return e.cause }

// ValidationErrors carries every problem found in one pass so the agent can fix
// them all at once instead of rediscovering them one call at a time.
type ValidationErrors []*FieldError

func (v ValidationErrors) Error() string {
	parts := make([]string, len(v))
	for i, e := range v {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "; ")
}

func (v ValidationErrors) Unwrap() []error {
	errs := make([]error, len(v))
	for i, e := range v {
		errs[i] = e
	}
	return errs
}

type validationCollector struct {
	errs ValidationErrors
}

// fieldMessage unwraps a FieldError down to its message, so re-reporting one
// under a different field does not stack two field names into the text.
func fieldMessage(err error) string {
	var fieldErr *FieldError
	if errors.As(err, &fieldErr) {
		return fieldErr.Message
	}
	return err.Error()
}

func (c *validationCollector) add(field, message string) {
	c.errs = append(c.errs, newFieldError(field, message, nil))
}

func (c *validationCollector) addCause(field, message string, cause error) {
	c.errs = append(c.errs, newFieldError(field, message, cause))
}

func (c *validationCollector) result() error {
	if len(c.errs) == 0 {
		return nil
	}
	return c.errs
}
