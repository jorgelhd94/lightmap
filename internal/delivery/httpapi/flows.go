package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jorgelhd94/lightmap/internal/domain/flow"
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

type flowResponse struct {
	ID          string             `json:"id"`
	ProjectID   string             `json:"projectId"`
	ProjectName string             `json:"projectName"`
	ProcessID   string             `json:"processId"`
	Key         string             `json:"key"`
	Name        string             `json:"name"`
	Entry       string             `json:"entry"`
	Summary     string             `json:"summary,omitempty"`
	Gaps        string             `json:"gaps"`
	Commit      string             `json:"commit,omitempty"`
	Crosses     []string           `json:"crosses"`
	Nodes       []flowNodeResponse `json:"nodes"`
	Edges       []flowEdgeResponse `json:"edges"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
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
	writeJSON(w, http.StatusOK, toFlowResponse(f, name))
}

func (h *Handler) deleteFlow(w http.ResponseWriter, r *http.Request) {
	if err := h.flows.DeleteFlow(r.Context(), chi.URLParam(r, "flowID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toFlowResponse(f *flow.Flow, projectName string) flowResponse {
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
		Crosses: crosses, Nodes: nodes, Edges: edges,
		CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt,
	}
}
