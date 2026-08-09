package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
)

type Handler struct {
	plans     *app.PlanService
	flows     *app.FlowService
	processes *app.ProcessService
	changes   app.TraceChangeRepository
	users     *app.UserService
	projects  *app.ProjectService
	userRepo  app.UserRepository
}

func NewHandler(plans *app.PlanService, flows *app.FlowService, processes *app.ProcessService, changes app.TraceChangeRepository, users *app.UserService, projects *app.ProjectService, userRepo app.UserRepository) *Handler {
	return &Handler{plans: plans, flows: flows, processes: processes, changes: changes, users: users, projects: projects, userRepo: userRepo}
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	id, ok := identityFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "no identity"})
		return
	}
	writeJSON(w, http.StatusOK, toUser(id))
}

func (h *Handler) listProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projects.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toProjects(projects))
}

type projectBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Repo        string `json:"repo"`
}

func (h *Handler) createProject(w http.ResponseWriter, r *http.Request) {
	var body projectBody
	if !decodeBody(w, r, &body) {
		return
	}
	created, err := h.projects.Create(r.Context(), app.SaveProjectInput(body))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toProject(*created))
}

func (h *Handler) updateProject(w http.ResponseWriter, r *http.Request) {
	var body projectBody
	if !decodeBody(w, r, &body) {
		return
	}
	updated, err := h.projects.Update(r.Context(), chi.URLParam(r, "projectID"), app.SaveProjectInput(body))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toProject(*updated))
}

func (h *Handler) deleteProject(w http.ResponseWriter, r *http.Request) {
	if err := h.projects.Delete(r.Context(), chi.URLParam(r, "projectID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listPlans(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := app.PlanFilter{
		ProjectID: query.Get("project"),
		Query:     query.Get("q"),
		Archived:  query.Get("archived") == "true",
		Limit:     atoiOr(query.Get("limit"), 50),
		Offset:    atoiOr(query.Get("offset"), 0),
	}
	for _, raw := range query["status"] {
		for _, candidate := range strings.Split(raw, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "" {
				continue
			}
			status, err := plan.ParseStatus(candidate)
			if err != nil {
				writeError(w, err)
				return
			}
			filter.Statuses = append(filter.Statuses, status)
		}
	}

	summaries, err := h.plans.ListPlans(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, planListResponse{
		Items: toPlanSummaries(summaries.Items),
		Total: summaries.Total,
	})
}

// The navigation asks for the shape of the queue, not for the queue.
func (h *Handler) planCounts(w http.ResponseWriter, r *http.Request) {
	counts, err := h.plans.PlanCounts(r.Context(), r.URL.Query().Get("project"))
	if err != nil {
		writeError(w, err)
		return
	}

	byStatus := make(map[string]int, len(counts.ByStatus))
	for status, n := range counts.ByStatus {
		byStatus[string(status)] = n
	}
	writeJSON(w, http.StatusOK, planCountsResponse{
		ByStatus:           byStatus,
		ByProject:          counts.ByProject,
		Archived:           counts.Archived,
		OpenQuestions:      counts.OpenQuestions,
		UnresolvedComments: counts.UnresolvedComments,
	})
}

type createPlanRequest struct {
	ProjectID string              `json:"projectId"`
	Title     string              `json:"title"`
	Summary   string              `json:"summary"`
	Blocks    []blockDraftRequest `json:"blocks"`
	Publish   bool                `json:"publish"`
}

type blockDraftRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func (h *Handler) createPlan(w http.ResponseWriter, r *http.Request) {
	var body createPlanRequest
	if !decodeBody(w, r, &body) {
		return
	}
	id, _ := identityFrom(r.Context())

	created, err := h.plans.CreatePlan(r.Context(), app.CreatePlanInput{
		ProjectID: body.ProjectID,
		Title:     body.Title,
		Summary:   body.Summary,
		Blocks:    toBlockDrafts(body.Blocks),
		CreatedBy: id.ID,
		Publish:   body.Publish,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, created)
}

func (h *Handler) getPlan(w http.ResponseWriter, r *http.Request) {
	p, err := h.plans.GetPlan(r.Context(), chi.URLParam(r, "planID"))
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

func (h *Handler) getPlanMarkdown(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, err := h.plans.GetPlan(ctx, chi.URLParam(r, "planID"))
	if err != nil {
		writeError(w, err)
		return
	}
	projectName, err := h.projectName(ctx, p.ProjectID)
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+markdownFilename(p)+"\"")
	if _, err := io.WriteString(w, p.Markdown(projectName)); err != nil {
		slog.Error("writing markdown", "error", err)
	}
}

type updatePlanRequest struct {
	Title   *string `json:"title,omitempty"`
	Summary *string `json:"summary,omitempty"`
}

func (h *Handler) updatePlan(w http.ResponseWriter, r *http.Request) {
	var body updatePlanRequest
	if !decodeBody(w, r, &body) {
		return
	}
	p, err := h.plans.UpdateDetails(r.Context(), chi.URLParam(r, "planID"),
		plan.PlanPatch{Title: body.Title, Summary: body.Summary})
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

type updateMarkdownRequest struct {
	Markdown string `json:"markdown"`
}

func (h *Handler) updatePlanMarkdown(w http.ResponseWriter, r *http.Request) {
	var body updateMarkdownRequest
	if !decodeBody(w, r, &body) {
		return
	}
	p, err := h.plans.UpdatePlanFromMarkdown(r.Context(), chi.URLParam(r, "planID"), body.Markdown)
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

// markdownFilename keeps the title recognisable while staying safe on every filesystem.
func markdownFilename(p *plan.Plan) string {
	var b strings.Builder
	for _, r := range strings.ToLower(p.Title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "plan"
	}
	if len(slug) > 60 {
		slug = strings.Trim(slug[:60], "-")
	}
	return slug + ".md"
}

func (h *Handler) publishPlan(w http.ResponseWriter, r *http.Request) {
	p, err := h.plans.PublishPlan(r.Context(), chi.URLParam(r, "planID"))
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

func (h *Handler) archivePlan(w http.ResponseWriter, r *http.Request) {
	p, err := h.plans.ArchivePlan(r.Context(), chi.URLParam(r, "planID"))
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

func (h *Handler) unarchivePlan(w http.ResponseWriter, r *http.Request) {
	p, err := h.plans.UnarchivePlan(r.Context(), chi.URLParam(r, "planID"))
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

// The plan is gone afterwards, so there is nothing to respond with.
func (h *Handler) deletePlan(w http.ResponseWriter, r *http.Request) {
	if err := h.plans.DeletePlan(r.Context(), chi.URLParam(r, "planID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type decisionRequest struct {
	Decision string `json:"decision"`
}

func (h *Handler) decidePlan(w http.ResponseWriter, r *http.Request) {
	var body decisionRequest
	if !decodeBody(w, r, &body) {
		return
	}
	id, _ := identityFrom(r.Context())

	p, err := h.plans.Decide(r.Context(), chi.URLParam(r, "planID"), app.Decision(body.Decision), id.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

func (h *Handler) listComments(w http.ResponseWriter, r *http.Request) {
	comments, err := h.plans.ListComments(r.Context(), chi.URLParam(r, "planID"))
	if err != nil {
		writeError(w, err)
		return
	}
	names, err := h.userNames(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	outdated, err := h.plans.OutdatedComments(r.Context(), chi.URLParam(r, "planID"), comments)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toComments(comments, names, outdated))
}

type addCommentRequest struct {
	BlockID string `json:"blockId"`
	Body    string `json:"body"`
}

func (h *Handler) addComment(w http.ResponseWriter, r *http.Request) {
	var body addCommentRequest
	if !decodeBody(w, r, &body) {
		return
	}
	id, _ := identityFrom(r.Context())

	created, err := h.plans.AddComment(r.Context(), app.AddCommentInput{
		PlanID:   chi.URLParam(r, "planID"),
		BlockID:  body.BlockID,
		AuthorID: id.ID,
		Body:     body.Body,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	names, err := h.userNames(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toComment(*created, names))
}

type updateBlockRequest struct {
	Payload json.RawMessage `json:"payload"`
}

func (h *Handler) updateBlock(w http.ResponseWriter, r *http.Request) {
	var body updateBlockRequest
	if !decodeBody(w, r, &body) {
		return
	}
	p, _, err := h.plans.UpdateBlockPayload(r.Context(), chi.URLParam(r, "planID"), chi.URLParam(r, "blockID"), body.Payload)
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
}

type resolveCommentRequest struct {
	Reply string `json:"reply"`
}

func (h *Handler) resolveComment(w http.ResponseWriter, r *http.Request) {
	var body resolveCommentRequest
	if !decodeBody(w, r, &body) {
		return
	}
	resolved, err := h.plans.ResolveComment(r.Context(), chi.URLParam(r, "commentID"), body.Reply)
	if err != nil {
		writeError(w, err)
		return
	}
	names, err := h.userNames(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toComment(*resolved, names))
}

type editCommentRequest struct {
	Body string `json:"body"`
}

func (h *Handler) editComment(w http.ResponseWriter, r *http.Request) {
	var body editCommentRequest
	if !decodeBody(w, r, &body) {
		return
	}
	edited, err := h.plans.EditComment(r.Context(), chi.URLParam(r, "commentID"), body.Body)
	if err != nil {
		writeError(w, err)
		return
	}
	names, err := h.userNames(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toComment(*edited, names))
}

func (h *Handler) deleteComment(w http.ResponseWriter, r *http.Request) {
	if err := h.plans.DeleteComment(r.Context(), chi.URLParam(r, "commentID")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) respondWithPlan(w http.ResponseWriter, r *http.Request, p *plan.Plan) {
	ctx := r.Context()

	comments, err := h.plans.ListComments(ctx, p.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	changes, err := h.plans.ChangesSinceReview(ctx, p)
	if err != nil {
		writeError(w, err)
		return
	}
	names, err := h.userNames(ctx)
	if err != nil {
		writeError(w, err)
		return
	}

	projectName, err := h.projectName(ctx, p.ProjectID)
	if err != nil {
		writeError(w, err)
		return
	}

	outdated, err := h.plans.OutdatedComments(ctx, p.ID, comments)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toPlanResponse(p, projectName, comments, changes, names, outdated))
}

// projectName falls back to the id when the project is gone, so a plan still renders.
func (h *Handler) projectName(ctx context.Context, projectID string) (string, error) {
	found, err := h.projects.Get(ctx, projectID)
	switch {
	case err == nil:
		return found.Name, nil
	case errors.Is(err, project.ErrNotFound):
		return projectID, nil
	default:
		return "", err
	}
}

func (h *Handler) userNames(ctx context.Context) (nameLookup, error) {
	users, err := h.userRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	names := make(nameLookup, len(users))
	for _, u := range users {
		names[u.ID] = u.Display()
	}
	return names, nil
}

func toBlockDrafts(blocks []blockDraftRequest) []plan.BlockDraft {
	out := make([]plan.BlockDraft, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, plan.BlockDraft{
			Type:    plan.BlockType(b.Type),
			Payload: b.Payload,
		})
	}
	return out
}

func atoiOr(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
