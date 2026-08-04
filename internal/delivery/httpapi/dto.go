package httpapi

import (
	"encoding/json"
	"time"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
	"github.com/jorgelhd94/lightmap/internal/domain/user"
)

type planSummaryResponse struct {
	ID                 string     `json:"id"`
	SourceID           string     `json:"sourceId"`
	SourceName         string     `json:"sourceName"`
	Title              string     `json:"title"`
	Status             string     `json:"status"`
	CreatedBy          string     `json:"createdBy"`
	CreatedByName      string     `json:"createdByName"`
	StepCount          int        `json:"stepCount"`
	OpenQuestions      int        `json:"openQuestions"`
	UnresolvedComments int        `json:"unresolvedComments"`
	HighestRisk        string     `json:"highestRisk"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	ArchivedAt         *time.Time `json:"archivedAt,omitempty"`
}

type stepResponse struct {
	ID        string   `json:"id"`
	ParentIDs []string `json:"parentIds"`
	Title     string   `json:"title"`
	Rationale string   `json:"rationale"`
	Risk      string   `json:"risk"`
	Position  int      `json:"position"`
	Refs      []string `json:"refs"`
}

type blockResponse struct {
	ID       string          `json:"id"`
	StepID   string          `json:"stepId"`
	Type     string          `json:"type"`
	Payload  json.RawMessage `json:"payload"`
	Position int             `json:"position"`
}

type commentResponse struct {
	ID         string     `json:"id"`
	StepID     string     `json:"stepId"`
	BlockID    string     `json:"blockId"`
	Anchor     string     `json:"anchor"`
	AuthorID   string     `json:"authorId"`
	AuthorName string     `json:"authorName"`
	Body       string     `json:"body"`
	Reply      string     `json:"reply"`
	Resolved   bool       `json:"resolved"`
	CanEdit    bool       `json:"canEdit"`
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
	SourceID      string            `json:"sourceId"`
	SourceName    string            `json:"sourceName"`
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
	Steps         []stepResponse    `json:"steps"`
	Blocks        []blockResponse   `json:"blocks"`
	Comments      []commentResponse `json:"comments"`
	Changes       []changeResponse  `json:"changes"`
	Actions       availableActions  `json:"actions"`
}

type changeResponse struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	StepID    string    `json:"stepId,omitempty"`
	StepTitle string    `json:"stepTitle,omitempty"`
	BlockID   string    `json:"blockId,omitempty"`
	BlockType string    `json:"blockType,omitempty"`
	Field     string    `json:"field,omitempty"`
	Before    string    `json:"before,omitempty"`
	After     string    `json:"after,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type sourceResponse struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	Name          string     `json:"name"`
	Location      string     `json:"location"`
	DefaultBranch string     `json:"defaultBranch"`
	IndexStatus   string     `json:"indexStatus"`
	LastIndexedAt *time.Time `json:"lastIndexedAt,omitempty"`
}

type userResponse struct {
	ID          string `json:"id"`
	GitHubLogin string `json:"githubLogin"`
	Name        string `json:"name"`
	AvatarURL   string `json:"avatarUrl"`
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
			SourceID:           s.SourceID,
			SourceName:         s.SourceName,
			Title:              s.Title,
			Status:             string(s.Status),
			CreatedBy:          s.CreatedBy,
			CreatedByName:      s.CreatedByName,
			StepCount:          s.StepCount,
			OpenQuestions:      s.OpenQuestions,
			UnresolvedComments: s.UnresolvedComments,
			HighestRisk:        string(s.HighestRisk),
			CreatedAt:          s.CreatedAt,
			UpdatedAt:          s.UpdatedAt,
			ArchivedAt:         s.ArchivedAt,
		})
	}
	return out
}

func toPlanResponse(p *plan.Plan, sourceName string, comments []plan.Comment, changes []plan.Change, names nameLookup) planResponse {
	steps := make([]stepResponse, 0, len(p.Steps))
	for _, s := range p.Steps {
		steps = append(steps, stepResponse{
			ID:        s.ID,
			ParentIDs: emptyIfNil(s.ParentIDs),
			Title:     s.Title,
			Rationale: s.Rationale,
			Risk:      string(s.Risk),
			Position:  s.Position,
			Refs:      emptyIfNil(s.Refs),
		})
	}

	blocks := make([]blockResponse, 0, len(p.Blocks))
	for _, b := range p.Blocks {
		blocks = append(blocks, blockResponse{
			ID:       b.ID,
			StepID:   b.StepID,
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
			StepID:    c.StepID,
			StepTitle: c.StepTitle,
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
		SourceID:      p.SourceID,
		SourceName:    sourceName,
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
		Steps:         steps,
		Blocks:        blocks,
		Comments:      toComments(comments, names),
		Changes:       edits,
		Actions:       actionsFor(p),
	}
}

func toComments(comments []plan.Comment, names nameLookup) []commentResponse {
	out := make([]commentResponse, 0, len(comments))
	for _, c := range comments {
		out = append(out, commentResponse{
			ID:         c.ID,
			StepID:     c.StepID,
			BlockID:    c.BlockID,
			Anchor:     c.Anchor(),
			AuthorID:   c.AuthorID,
			AuthorName: names.of(c.AuthorID),
			Body:       c.Body,
			Reply:      c.Reply,
			Resolved:   c.Resolved,
			CanEdit:    c.CanEdit(),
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

func toSources(items []source.Source) []sourceResponse {
	out := make([]sourceResponse, 0, len(items))
	for _, s := range items {
		out = append(out, sourceResponse{
			ID:            s.ID,
			Kind:          string(s.Kind),
			Name:          s.Name,
			Location:      s.Location,
			DefaultBranch: s.DefaultBranch,
			IndexStatus:   s.IndexStatus,
			LastIndexedAt: s.LastIndexedAt,
		})
	}
	return out
}

func toUser(u *user.User) userResponse {
	return userResponse{ID: u.ID, GitHubLogin: u.GitHubLogin, Name: u.Name, AvatarURL: u.AvatarURL}
}

func emptyIfNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
