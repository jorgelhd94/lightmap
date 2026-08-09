package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/process"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type errorResponse struct {
	Error  string       `json:"error"`
	Fields []fieldError `json:"fields,omitempty"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var validation plan.ValidationErrors
	if errors.As(err, &validation) {
		fields := make([]fieldError, 0, len(validation))
		for _, e := range validation {
			fields = append(fields, fieldError{Field: e.Field, Message: e.Message})
		}
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "the plan is not valid", Fields: fields})
		return
	}

	var flowInvalid *flow.ValidationError
	if errors.As(err, &flowInvalid) {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Error:  "the flow is not valid",
			Fields: flowFields(flowInvalid.Fields),
		})
		return
	}

	var processInvalid *process.ValidationError
	if errors.As(err, &processInvalid) {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Error:  "the lifecycle is not valid",
			Fields: processFields(processInvalid.Fields),
		})
		return
	}

	var field *plan.FieldError
	if errors.As(err, &field) {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{
			Error:  field.Error(),
			Fields: []fieldError{{Field: field.Field, Message: field.Message}},
		})
		return
	}

	switch {
	case errors.Is(err, app.ErrNotFound),
		errors.Is(err, plan.ErrNotFound),
		errors.Is(err, project.ErrNotFound),
		errors.Is(err, app.ErrFlowNotFound),
		errors.Is(err, app.ErrProcessNotFound),
		errors.Is(err, user.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, plan.ErrTransitionDenied),
		errors.Is(err, plan.ErrNotEditable),
		errors.Is(err, plan.ErrArchived),
		errors.Is(err, plan.ErrNotArchived),
		errors.Is(err, plan.ErrCommentResolved),
		errors.Is(err, plan.ErrStaleRevision),
		errors.Is(err, app.ErrConflict):
		writeJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})
	case errors.Is(err, app.ErrValidation),
		errors.Is(err, plan.ErrInvalidStatus):
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: err.Error()})
	default:
		slog.Error("unhandled request failure", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
	}
}

func decodeBody(w http.ResponseWriter, r *http.Request, target any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body: " + err.Error()})
		return false
	}
	return true
}

func flowFields(in []flow.FieldError) []fieldError {
	out := make([]fieldError, 0, len(in))
	for _, e := range in {
		out = append(out, fieldError{Field: e.Field, Message: e.Message})
	}
	return out
}

func processFields(in []process.FieldError) []fieldError {
	out := make([]fieldError, 0, len(in))
	for _, e := range in {
		out = append(out, fieldError{Field: e.Field, Message: e.Message})
	}
	return out
}
