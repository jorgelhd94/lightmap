package httpapi

import (
	"encoding/json"
	"time"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/project"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type planSummaryResponse struct {
	ID                 string     `json:"id"`
	ProjectID          string     `json:"projectId"`
	ProjectName        string     `json:"projectName"`
	Title              string     `json:"title"`
	Status             string     `json:"status"`
	CreatedBy          string     `json:"createdBy"`
	CreatedByName      string     `json:"createdByName"`
	BlockCount         int        `json:"blockCount"`
	OpenQuestions      int        `json:"openQuestions"`
	UnresolvedComments int        `json:"unresolvedComments"`
	Alert              string     `json:"alert,omitempty"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	ArchivedAt         *time.Time `json:"archivedAt,omitempty"`
}

type blockResponse struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Payload  json.RawMessage `json:"payload"`
	Position int             `json:"position"`
}

// The total is what lets a list say it is showing a slice rather than everything there is.
type planListResponse struct {
	Items []planSummaryResponse `json:"items"`
	Total int                   `json:"total"`
}

type planCountsResponse struct {
	ByStatus           map[string]int `json:"byStatus"`
	ByProject          map[string]int `json:"byProject"`
	Archived           int            `json:"archived"`
	OpenQuestions      int            `json:"openQuestions"`
	UnresolvedComments int            `json:"unresolvedComments"`
}

type commentResponse struct {
	ID         string     `json:"id"`
	BlockID    string     `json:"blockId"`
	Anchor     string     `json:"anchor"`
	AuthorID   string     `json:"authorId"`
	AuthorName string     `json:"authorName"`
	Body       string     `json:"body"`
	Reply      string     `json:"reply"`
	Resolved   bool       `json:"resolved"`
	CanEdit    bool       `json:"canEdit"`
	Outdated   bool       `json:"outdated"`
	CreatedAt  time.Time  `json:"createdAt"`
	ResolvedAt *time.Time `json:"resolvedAt,omitempty"`
	EditedAt   *time.Time `json:"editedAt,omitempty"`
}

type availableActions struct {
	CanPublish        bool `json:"canPublish"`
	CanApprove        bool `json:"canApprove"`
	CanRequestChanges bool `json:"canRequestChanges"`
	CanReject         bool `json:"canReject"`
	CanMarkDone       bool `json:"canMarkDone"`
	CanComment        bool `json:"canComment"`
	CanEditBlocks     bool `json:"canEditBlocks"`
	CanArchive        bool `json:"canArchive"`
	CanUnarchive      bool `json:"canUnarchive"`
	CanDelete         bool `json:"canDelete"`
}

type planResponse struct {
	ID            string            `json:"id"`
	ProjectID     string            `json:"projectId"`
	ProjectName   string            `json:"projectName"`
	Title         string            `json:"title"`
	Summary       string            `json:"summary"`
	Language      string            `json:"language"`
	Revision      int               `json:"revision"`
	Status        string            `json:"status"`
	CreatedBy     string            `json:"createdBy"`
	CreatedByName string            `json:"createdByName"`
	AgentSession  string            `json:"agentSession"`
	DecidedBy     string            `json:"decidedBy"`
	DecidedByName string            `json:"decidedByName"`
	DecidedAt     *time.Time        `json:"decidedAt,omitempty"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
	ArchivedAt    *time.Time        `json:"archivedAt,omitempty"`
	Blocks        []blockResponse   `json:"blocks"`
	Comments      []commentResponse `json:"comments"`
	Changes       []changeResponse  `json:"changes"`
	Actions       availableActions  `json:"actions"`
}

type changeResponse struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	BlockID   string    `json:"blockId,omitempty"`
	BlockType string    `json:"blockType,omitempty"`
	Field     string    `json:"field,omitempty"`
	Before    string    `json:"before,omitempty"`
	After     string    `json:"after,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type projectResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Repo        string    `json:"repo"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type userResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type nameLookup map[string]string

func (l nameLookup) of(id string) string {
	if name, ok := l[id]; ok {
		return name
	}
	return id
}

func toPlanSummaries(items []app.PlanSummary) []planSummaryResponse {
	out := make([]planSummaryResponse, 0, len(items))
	for _, s := range items {
		out = append(out, planSummaryResponse{
			ID:                 s.ID,
			ProjectID:          s.ProjectID,
			ProjectName:        s.ProjectName,
			Title:              s.Title,
			Status:             string(s.Status),
			CreatedBy:          s.CreatedBy,
			CreatedByName:      s.CreatedByName,
			BlockCount:         s.BlockCount,
			OpenQuestions:      s.OpenQuestions,
			UnresolvedComments: s.UnresolvedComments,
			Alert:              orEmpty(s.Alert),
			CreatedAt:          s.CreatedAt,
			UpdatedAt:          s.UpdatedAt,
			ArchivedAt:         s.ArchivedAt,
		})
	}
	return out
}

func toPlanResponse(p *plan.Plan, projectName string, comments []plan.Comment, changes []plan.Change, names nameLookup, outdated map[string]bool) planResponse {
	blocks := make([]blockResponse, 0, len(p.Blocks))
	for _, b := range p.Blocks {
		blocks = append(blocks, blockResponse{
			ID:       b.ID,
			Type:     string(b.Type),
			Payload:  b.Payload,
			Position: b.Position,
		})
	}

	edits := make([]changeResponse, 0, len(changes))
	for _, c := range changes {
		edits = append(edits, changeResponse{
			ID:        c.ID,
			Kind:      string(c.Kind),
			BlockID:   c.BlockID,
			BlockType: string(c.BlockType),
			Field:     c.Field,
			Before:    c.Before,
			After:     c.After,
			CreatedAt: c.CreatedAt,
		})
	}

	return planResponse{
		ID:            p.ID,
		ProjectID:     p.ProjectID,
		ProjectName:   projectName,
		Title:         p.Title,
		Summary:       p.Summary,
		Language:      p.Language,
		Revision:      p.Revision,
		Status:        string(p.Status),
		CreatedBy:     p.CreatedBy,
		CreatedByName: names.of(p.CreatedBy),
		AgentSession:  p.AgentSession,
		DecidedBy:     p.DecidedBy,
		DecidedByName: names.of(p.DecidedBy),
		DecidedAt:     p.DecidedAt,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
		ArchivedAt:    p.ArchivedAt,
		Blocks:        blocks,
		Comments:      toComments(comments, names, outdated),
		Changes:       edits,
		Actions:       actionsFor(p),
	}
}

// A comment just written, just resolved or just reworded is current by construction, so the write
// responses carry no outdated set to consult.
func toComment(c plan.Comment, names nameLookup) commentResponse {
	return toComments([]plan.Comment{c}, names, nil)[0]
}

func toComments(comments []plan.Comment, names nameLookup, outdated map[string]bool) []commentResponse {
	out := make([]commentResponse, 0, len(comments))
	for _, c := range comments {
		out = append(out, commentResponse{
			ID:         c.ID,
			BlockID:    c.BlockID,
			Anchor:     c.Anchor(),
			AuthorID:   c.AuthorID,
			AuthorName: names.of(c.AuthorID),
			Body:       c.Body,
			Reply:      c.Reply,
			Resolved:   c.Resolved,
			CanEdit:    c.CanEdit(),
			Outdated:   outdated[c.ID],
			CreatedAt:  c.CreatedAt,
			ResolvedAt: c.ResolvedAt,
			EditedAt:   c.EditedAt,
		})
	}
	return out
}

func actionsFor(p *plan.Plan) availableActions {
	if p.IsArchived() {
		return availableActions{CanUnarchive: true, CanDelete: p.CanDelete()}
	}

	allows := func(to plan.Status) bool { return p.Status.CanTransitionTo(to) == nil }
	return availableActions{
		CanPublish:        allows(plan.StatusInReview),
		CanApprove:        allows(plan.StatusApproved),
		CanRequestChanges: allows(plan.StatusChangesRequested),
		CanReject:         allows(plan.StatusRejected),
		CanMarkDone:       allows(plan.StatusDone),
		CanComment:        !p.Status.IsTerminal(),
		CanEditBlocks:     p.Status.AllowsEditing(),
		CanArchive:        true,
	}
}

func toProjects(items []project.Project) []projectResponse {
	out := make([]projectResponse, 0, len(items))
	for _, p := range items {
		out = append(out, toProject(p))
	}
	return out
}

func toProject(p project.Project) projectResponse {
	return projectResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Repo:        p.Repo,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toUser(u *user.User) userResponse {
	return userResponse{ID: u.ID, Name: u.Name}
}

func emptyIfNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// A plan with nothing to warn about carries no tone at all, which is not the same as a quiet one.
func orEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
