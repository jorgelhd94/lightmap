package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

type documentRequest struct {
	Revision int            `json:"revision"`
	Title    string         `json:"title"`
	Summary  string         `json:"summary"`
	Language string         `json:"language"`
	Nodes    []documentNode `json:"nodes"`
}

// A block never states its owner: the server derives it from the step above, so the document and
// the stored ownership cannot disagree.
type documentNode struct {
	Kind    string          `json:"kind"`
	ID      string          `json:"id"`
	Type    plan.BlockType  `json:"type,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`

	Title     string    `json:"title,omitempty"`
	Rationale string    `json:"rationale,omitempty"`
	Risk      plan.Risk `json:"risk,omitempty"`
	Refs      []string  `json:"refs,omitempty"`
	Parents   []string  `json:"parents,omitempty"`
}

func (h *Handler) updatePlanDocument(w http.ResponseWriter, r *http.Request) {
	var body documentRequest
	if !decodeBody(w, r, &body) {
		return
	}

	doc, err := body.document()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	p, err := h.plans.UpdateDocument(r.Context(), chi.URLParam(r, "planID"), doc, body.Revision)
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

func (b documentRequest) document() (*plan.Document, error) {
	doc := &plan.Document{Title: b.Title, Summary: b.Summary, Language: b.Language}
	for i, node := range b.Nodes {
		switch node.Kind {
		case "step":
			doc.Add(plan.StepNode(plan.StepDraft{
				ID: node.ID, Title: node.Title, Rationale: node.Rationale,
				Risk: node.Risk, Refs: node.Refs, ParentIDs: node.Parents,
			}))
		case "block":
			doc.Add(plan.BlockNode(plan.BlockDraft{Type: node.Type, Payload: node.Payload}.WithID(node.ID)))
		default:
			return nil, fmt.Errorf("nodes[%d].kind must be \"step\" or \"block\", got %q", i, node.Kind)
		}
	}
	return doc, nil
}
