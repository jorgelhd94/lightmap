package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

type flowNodeResponse struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	Detail  string `json:"detail,omitempty"`
	File    string `json:"file"`
	Symbol  string `json:"symbol,omitempty"`
	Line    int    `json:"line"`
	Service string `json:"service,omitempty"`
}

type flowEdgeResponse struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
	Kind  string `json:"kind"`
}

// changeResponse is the same row for a flow and for a lifecycle: they are re-recorded the same
// way and the reader asks the same question of both.
type traceChangeResponse struct {
	Kind       string `json:"kind"`
	Ref        string `json:"ref"`
	Label      string `json:"label"`
	Before     string `json:"before,omitempty"`
	After      string `json:"after,omitempty"`
	Structural bool   `json:"structural"`
}

func toTraceChanges(changes []trace.Change) []traceChangeResponse {
	out := make([]traceChangeResponse, 0, len(changes))
	for _, c := range changes {
		out = append(out, traceChangeResponse{
			Kind: string(c.Kind), Ref: c.Ref, Label: c.Label,
			Before: c.Before, After: c.After, Structural: c.Structural(),
		})
	}
	return out
}

type flowResponse struct {
	ID          string   `json:"id"`
	ProjectID   string   `json:"projectId"`
	ProjectName string   `json:"projectName"`
	ProcessID   string   `json:"processId"`
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Entry       string   `json:"entry"`
	Summary     string   `json:"summary,omitempty"`
	Gaps        string   `json:"gaps"`
	Commit      string   `json:"commit,omitempty"`
	Crosses     []string `json:"crosses"`
	// What the most recent re-recording moved. Empty on a flow recorded once.
	Changes   []traceChangeResponse `json:"changes"`
	Nodes     []flowNodeResponse    `json:"nodes"`
	Edges     []flowEdgeResponse    `json:"edges"`
	CreatedAt time.Time             `json:"createdAt"`
	UpdatedAt time.Time             `json:"updatedAt"`
}

type flowSummaryResponse struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"projectId"`
	ProcessID string    `json:"processId"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Entry     string    `json:"entry"`
	NodeCount int       `json:"nodeCount"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (h *Handler) listFlows(w http.ResponseWriter, r *http.Request) {
	found, err := h.flows.ListFlows(r.Context(), r.URL.Query().Get("project"))
	if err != nil {
		writeError(w, err)
		return
	}

	out := make([]flowSummaryResponse, 0, len(found))
	for _, f := range found {
		out = append(out, flowSummaryResponse{
			ID: f.ID, ProjectID: f.ProjectID, ProcessID: f.ProcessID, Key: f.Key, Name: f.Name,
			Entry: f.Entry, NodeCount: f.NodeCount, UpdatedAt: f.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) getFlow(w http.ResponseWriter, r *http.Request) {
	f, err := h.flows.GetFlow(r.Context(), chi.URLParam(r, "flowID"))
	if err != nil {
		writeError(w, err)
		return
	}
	name, err := h.projectName(r.Context(), f.ProjectID)
	if err != nil {
		writeError(w, err)
		return
	}
	changes, err := h.changes.Latest(r.Context(), trace.SubjectFlow, f.ID, f.UpdatedAt)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toFlowResponse(f, name, changes))
}

func (h *Handler) deleteFlow(w http.ResponseWriter, r *http.Request) {
	if err := h.flows.DeleteFlow(r.Context(), chi.URLParam(r, "flowID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toFlowResponse(f *flow.Flow, projectName string, changes []trace.Change) flowResponse {
	nodes := make([]flowNodeResponse, 0, len(f.Nodes))
	for _, n := range f.Nodes {
		nodes = append(nodes, flowNodeResponse{
			ID: n.ID, Kind: string(n.Kind), Label: n.Label, Detail: n.Detail,
			File: n.File, Symbol: n.Symbol, Line: n.Line, Service: n.Service,
		})
	}
	edges := make([]flowEdgeResponse, 0, len(f.Edges))
	for _, e := range f.Edges {
		edges = append(edges, flowEdgeResponse{From: e.From, To: e.To, Label: e.Label, Kind: string(e.Kind)})
	}

	crosses := f.Crosses()
	if crosses == nil {
		crosses = []string{}
	}
	return flowResponse{
		ID: f.ID, ProjectID: f.ProjectID, ProjectName: projectName,
		ProcessID: f.ProcessID, Key: f.Key, Name: f.Name, Entry: f.Entry, Summary: f.Summary, Gaps: f.Gaps, Commit: f.Commit,
		Crosses: crosses, Changes: toTraceChanges(changes), Nodes: nodes, Edges: edges,
		CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt,
	}
}
