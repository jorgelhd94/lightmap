package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jorgelhd94/lightmap/internal/domain/process"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

type stateResponse struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"`
	File   string `json:"file"`
	Symbol string `json:"symbol,omitempty"`
	Line   int    `json:"line"`
}

type transitionResponse struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Trigger string `json:"trigger"`
	Detail  string `json:"detail,omitempty"`
	Flow    string `json:"flow,omitempty"`
	FlowID  string `json:"flowId,omitempty"`
	File    string `json:"file"`
	Symbol  string `json:"symbol,omitempty"`
	Line    int    `json:"line"`
	Unwired bool   `json:"unwired"`
}

type processResponse struct {
	ID          string               `json:"id"`
	ProjectID   string               `json:"projectId"`
	ProjectName string               `json:"projectName"`
	Name        string               `json:"name"`
	Entity      string               `json:"entity"`
	Summary     string               `json:"summary,omitempty"`
	Commit      string               `json:"commit,omitempty"`
	States      []stateResponse      `json:"states"`
	Transitions []transitionResponse `json:"transitions"`
	// The states nothing can leave that are not endings — derived, never stored.
	Stuck []string `json:"stuck"`
	// What the most recent re-recording moved.
	Changes   []traceChangeResponse `json:"changes"`
	CreatedAt time.Time             `json:"createdAt"`
	UpdatedAt time.Time             `json:"updatedAt"`
}

type processSummaryResponse struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"projectId"`
	Name       string    `json:"name"`
	Entity     string    `json:"entity"`
	StateCount int       `json:"stateCount"`
	FlowCount  int       `json:"flowCount"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (h *Handler) listProcesses(w http.ResponseWriter, r *http.Request) {
	found, err := h.processes.ListProcesses(r.Context(), r.URL.Query().Get("project"))
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]processSummaryResponse, 0, len(found))
	for _, p := range found {
		out = append(out, processSummaryResponse{
			ID: p.ID, ProjectID: p.ProjectID, Name: p.Name, Entity: p.Entity,
			StateCount: p.StateCount, FlowCount: p.FlowCount, UpdatedAt: p.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) getProcess(w http.ResponseWriter, r *http.Request) {
	p, err := h.processes.GetProcess(r.Context(), chi.URLParam(r, "processID"))
	if err != nil {
		writeError(w, err)
		return
	}
	name, err := h.projectName(r.Context(), p.ProjectID)
	if err != nil {
		writeError(w, err)
		return
	}

	// A transition names its flow by key; the reader needs something to click.
	flows, err := h.flows.ListFlows(r.Context(), p.ProjectID)
	if err != nil {
		writeError(w, err)
		return
	}
	byKey := map[string]string{}
	for _, f := range flows {
		if f.ProcessID == p.ID && f.Key != "" {
			byKey[f.Key] = f.ID
		}
	}

	changes, err := h.changes.Latest(r.Context(), trace.SubjectProcess, p.ID, p.UpdatedAt)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toProcessResponse(p, name, byKey, changes))
}

func (h *Handler) deleteProcess(w http.ResponseWriter, r *http.Request) {
	if err := h.processes.DeleteProcess(r.Context(), chi.URLParam(r, "processID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toProcessResponse(p *process.Process, projectName string, flowIDs map[string]string, changes []trace.Change) processResponse {
	states := make([]stateResponse, 0, len(p.States))
	for _, s := range p.States {
		states = append(states, stateResponse{
			ID: s.ID, Key: s.Key, Name: s.Name, Kind: string(s.Kind),
			Detail: s.Detail, File: s.File, Symbol: s.Symbol, Line: s.Line,
		})
	}
	moves := make([]transitionResponse, 0, len(p.Transitions))
	for _, t := range p.Transitions {
		moves = append(moves, transitionResponse{
			From: t.From, To: t.To, Trigger: t.Trigger, Detail: t.Detail,
			Flow: t.Flow, FlowID: flowIDs[t.Flow],
			File: t.File, Symbol: t.Symbol, Line: t.Line, Unwired: t.Unwired,
		})
	}

	stuck := []string{}
	for _, s := range p.Stuck() {
		stuck = append(stuck, s.Key)
	}

	return processResponse{
		ID: p.ID, ProjectID: p.ProjectID, ProjectName: projectName,
		Name: p.Name, Entity: p.Entity, Summary: p.Summary, Commit: p.Commit,
		States: states, Transitions: moves, Stuck: stuck, Changes: toTraceChanges(changes),
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}
