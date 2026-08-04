package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

type documentRequest struct {
	Revision int             `json:"revision"`
	Title    string          `json:"title"`
	Summary  string          `json:"summary"`
	Language string          `json:"language"`
	Blocks   []documentBlock `json:"blocks"`
}

type documentBlock struct {
	/// Empty on a block the editor just created; the server mints it.
	ID      string          `json:"id"`
	Type    plan.BlockType  `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func (h *Handler) updatePlanDocument(w http.ResponseWriter, r *http.Request) {
	var body documentRequest
	if !decodeBody(w, r, &body) {
		return
	}

	doc := &plan.Document{Title: body.Title, Summary: body.Summary, Language: body.Language}
	for _, block := range body.Blocks {
		doc.Add(plan.BlockDraft{Type: block.Type, Payload: block.Payload}.WithID(block.ID))
	}

	p, err := h.plans.UpdateDocument(r.Context(), chi.URLParam(r, "planID"), doc, body.Revision)
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}
