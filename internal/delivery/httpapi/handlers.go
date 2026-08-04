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
	"github.com/jorgelhd94/lightmap/internal/domain/source"
)

type Handler struct {
	plans      *app.PlanService
	users      *app.UserService
	sources    app.SourceRepository
	userRepo   app.UserRepository
	localLogin string
}

func NewHandler(plans *app.PlanService, users *app.UserService, sources app.SourceRepository, userRepo app.UserRepository, localLogin string) *Handler {
	return &Handler{plans: plans, users: users, sources: sources, userRepo: userRepo, localLogin: localLogin}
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

func (h *Handler) listSources(w http.ResponseWriter, r *http.Request) {
	sources, err := h.sources.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSources(sources))
}

func (h *Handler) listPlans(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := app.PlanFilter{
		SourceID: query.Get("source"),
		Query:    query.Get("q"),
		Archived: query.Get("archived") == "true",
		Limit:    atoiOr(query.Get("limit"), 50),
		Offset:   atoiOr(query.Get("offset"), 0),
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
	writeJSON(w, http.StatusOK, toPlanSummaries(summaries))
}

type createPlanRequest struct {
	SourceID string              `json:"sourceId"`
	Title    string              `json:"title"`
	Summary  string              `json:"summary"`
	Steps    []stepDraftRequest  `json:"steps"`
	Blocks   []blockDraftRequest `json:"blocks"`
	Publish  bool                `json:"publish"`
}

type stepDraftRequest struct {
	ID        string   `json:"id"`
	Parents   []string `json:"parents"`
	Title     string   `json:"title"`
	Rationale string   `json:"rationale"`
	Risk      string   `json:"risk"`
	Refs      []string `json:"refs"`
}

type blockDraftRequest struct {
	Step    string          `json:"step"`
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
		SourceID:  body.SourceID,
		Title:     body.Title,
		Summary:   body.Summary,
		Steps:     toStepDrafts(body.Steps),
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
	sourceName, err := h.sourceName(ctx, p.SourceID)
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+markdownFilename(p)+"\"")
	if _, err := io.WriteString(w, p.Markdown(sourceName)); err != nil {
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

type updateStepRequest struct {
	Title     *string   `json:"title,omitempty"`
	Rationale *string   `json:"rationale,omitempty"`
	Risk      *string   `json:"risk,omitempty"`
	Refs      *[]string `json:"refs,omitempty"`
}

func (h *Handler) updateStep(w http.ResponseWriter, r *http.Request) {
	var body updateStepRequest
	if !decodeBody(w, r, &body) {
		return
	}
	patch := plan.StepPatch{Title: body.Title, Rationale: body.Rationale, Refs: body.Refs}
	if body.Risk != nil {
		risk := plan.Risk(*body.Risk)
		patch.Risk = &risk
	}

	p, _, err := h.plans.UpdateStep(r.Context(), chi.URLParam(r, "planID"), chi.URLParam(r, "stepID"), patch)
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
	writeJSON(w, http.StatusOK, toComments(comments, names))
}

type addCommentRequest struct {
	StepID  string `json:"stepId"`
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
		StepID:   body.StepID,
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
	writeJSON(w, http.StatusCreated, toComments([]plan.Comment{*created}, names)[0])
}

type answerQuestionRequest struct {
	Answer string `json:"answer"`
}

func (h *Handler) answerQuestion(w http.ResponseWriter, r *http.Request) {
	var body answerQuestionRequest
	if !decodeBody(w, r, &body) {
		return
	}
	p, _, err := h.plans.AnswerQuestion(r.Context(), chi.URLParam(r, "planID"), chi.URLParam(r, "blockID"), body.Answer)
	if err != nil {
		writeError(w, err)
		return
	}
	h.respondWithPlan(w, r, p)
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
	writeJSON(w, http.StatusOK, toComments([]plan.Comment{*resolved}, names)[0])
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
	writeJSON(w, http.StatusOK, toComments([]plan.Comment{*edited}, names)[0])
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

	sourceName, err := h.sourceName(ctx, p.SourceID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toPlanResponse(p, sourceName, comments, changes, names))
}

// sourceName falls back to the id when the source is gone, so a plan still renders.
func (h *Handler) sourceName(ctx context.Context, sourceID string) (string, error) {
	src, err := h.sources.Get(ctx, sourceID)
	switch {
	case err == nil:
		return src.Name, nil
	case errors.Is(err, source.ErrNotFound):
		return sourceID, nil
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

func toStepDrafts(steps []stepDraftRequest) []plan.StepDraft {
	out := make([]plan.StepDraft, 0, len(steps))
	for _, s := range steps {
		out = append(out, plan.StepDraft{
			ID:        s.ID,
			ParentIDs: s.Parents,
			Title:     s.Title,
			Rationale: s.Rationale,
			Risk:      plan.Risk(s.Risk),
			Refs:      s.Refs,
		})
	}
	return out
}

func toBlockDrafts(blocks []blockDraftRequest) []plan.BlockDraft {
	out := make([]plan.BlockDraft, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, plan.BlockDraft{
			StepID:  b.Step,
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
