package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jorgelhd94/lighten/internal/app"
	"github.com/jorgelhd94/lighten/internal/domain/plan"
)

type PlanRepo struct {
	db *DB
}

func NewPlanRepo(db *DB) *PlanRepo { return &PlanRepo{db: db} }

func (r *PlanRepo) Create(ctx context.Context, p *plan.Plan) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO plans (id, source_id, title, summary, language, status, created_by, agent_session,
			                   decided_by, decided_at, archived_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, p.SourceID, p.Title, p.Summary, p.Language, string(p.Status), p.CreatedBy, p.AgentSession,
			p.DecidedBy, formatNullableTime(p.DecidedAt), formatNullableTime(p.ArchivedAt),
			formatTime(p.CreatedAt), formatTime(p.UpdatedAt))
		if err != nil {
			return fmt.Errorf("inserting plan: %w", err)
		}
		return writeStepsAndBlocks(ctx, tx, p)
	})
}

func (r *PlanRepo) Save(ctx context.Context, p *plan.Plan) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE plans SET title = ?, summary = ?, language = ?, status = ?, decided_by = ?,
			                 decided_at = ?, archived_at = ?, updated_at = ?
			WHERE id = ?`,
			p.Title, p.Summary, p.Language, string(p.Status), p.DecidedBy, formatNullableTime(p.DecidedAt),
			formatNullableTime(p.ArchivedAt), formatTime(p.UpdatedAt), p.ID)
		if err != nil {
			return fmt.Errorf("updating plan: %w", err)
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return plan.ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM plan_steps WHERE plan_id = ?`, p.ID); err != nil {
			return fmt.Errorf("clearing steps: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM plan_blocks WHERE plan_id = ?`, p.ID); err != nil {
			return fmt.Errorf("clearing blocks: %w", err)
		}
		if err := writeStepsAndBlocks(ctx, tx, p); err != nil {
			return err
		}
		return detachOrphanedComments(ctx, tx, p)
	})
}

func writeStepsAndBlocks(ctx context.Context, tx *sql.Tx, p *plan.Plan) error {
	for _, s := range p.Steps {
		parents, err := json.Marshal(nonNilList(s.ParentIDs))
		if err != nil {
			return err
		}
		refs, err := json.Marshal(nonNilList(s.Refs))
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_steps (plan_id, id, parent_ids, title, rationale, risk, position, refs)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, s.ID, string(parents), s.Title, s.Rationale, string(s.Risk), s.Position, string(refs)); err != nil {
			return fmt.Errorf("inserting step %q: %w", s.ID, err)
		}
	}
	for _, b := range p.Blocks {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_blocks (id, plan_id, step_id, type, payload, position)
			VALUES (?, ?, ?, ?, ?, ?)`,
			b.ID, p.ID, b.StepID, string(b.Type), string(b.Payload), b.Position); err != nil {
			return fmt.Errorf("inserting block %q: %w", b.ID, err)
		}
	}
	return nil
}

// detachOrphanedComments keeps feedback visible when a revision replaced the
// block or step it was anchored to, instead of leaving it pointing at nothing.
func detachOrphanedComments(ctx context.Context, tx *sql.Tx, p *plan.Plan) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE comments SET block_id = ''
		WHERE plan_id = ? AND block_id <> ''
		  AND block_id NOT IN (SELECT id FROM plan_blocks WHERE plan_id = ?)`, p.ID, p.ID); err != nil {
		return fmt.Errorf("detaching block comments: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE comments SET step_id = ''
		WHERE plan_id = ? AND step_id <> ''
		  AND step_id NOT IN (SELECT id FROM plan_steps WHERE plan_id = ?)`, p.ID, p.ID); err != nil {
		return fmt.Errorf("detaching step comments: %w", err)
	}
	return nil
}

// Delete relies on the ON DELETE CASCADE declared on plan_steps, plan_blocks
// and comments, so the plan and everything anchored to it go in one statement.
func (r *PlanRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM plans WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting plan: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return plan.ErrNotFound
	}
	return nil
}

func (r *PlanRepo) Get(ctx context.Context, id string) (*plan.Plan, error) {
	var (
		p          plan.Plan
		status     string
		createdAt  string
		updatedAt  string
		decidedAt  sql.NullString
		archivedAt sql.NullString
	)
	err := r.db.QueryRowContext(ctx, `
		SELECT id, source_id, title, summary, language, status, created_by, agent_session,
		       decided_by, decided_at, archived_at, created_at, updated_at
		FROM plans WHERE id = ?`, id).
		Scan(&p.ID, &p.SourceID, &p.Title, &p.Summary, &p.Language, &status, &p.CreatedBy, &p.AgentSession,
			&p.DecidedBy, &decidedAt, &archivedAt, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, plan.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading plan: %w", err)
	}
	p.Status = plan.Status(status)
	if p.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if p.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return nil, err
	}
	if p.DecidedAt, err = parseNullableTime(decidedAt); err != nil {
		return nil, err
	}
	if p.ArchivedAt, err = parseNullableTime(archivedAt); err != nil {
		return nil, err
	}

	if p.Steps, err = r.loadSteps(ctx, id); err != nil {
		return nil, err
	}
	if p.Blocks, err = r.loadBlocks(ctx, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlanRepo) loadSteps(ctx context.Context, planID string) ([]plan.Step, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, parent_ids, title, rationale, risk, position, refs
		FROM plan_steps WHERE plan_id = ? ORDER BY position, id`, planID)
	if err != nil {
		return nil, fmt.Errorf("loading steps: %w", err)
	}
	defer rows.Close()

	var steps []plan.Step
	for rows.Next() {
		var (
			s       plan.Step
			parents string
			refs    string
			risk    string
		)
		if err := rows.Scan(&s.ID, &parents, &s.Title, &s.Rationale, &risk, &s.Position, &refs); err != nil {
			return nil, err
		}
		s.Risk = plan.Risk(risk)
		if err := json.Unmarshal([]byte(parents), &s.ParentIDs); err != nil {
			return nil, fmt.Errorf("decoding parents of step %q: %w", s.ID, err)
		}
		if err := json.Unmarshal([]byte(refs), &s.Refs); err != nil {
			return nil, fmt.Errorf("decoding refs of step %q: %w", s.ID, err)
		}
		steps = append(steps, s)
	}
	return steps, rows.Err()
}

func (r *PlanRepo) loadBlocks(ctx context.Context, planID string) ([]plan.Block, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, step_id, type, payload, position
		FROM plan_blocks WHERE plan_id = ? ORDER BY position, id`, planID)
	if err != nil {
		return nil, fmt.Errorf("loading blocks: %w", err)
	}
	defer rows.Close()

	var blocks []plan.Block
	for rows.Next() {
		var (
			b       plan.Block
			kind    string
			payload string
		)
		if err := rows.Scan(&b.ID, &b.StepID, &kind, &payload, &b.Position); err != nil {
			return nil, err
		}
		b.Type = plan.BlockType(kind)
		b.Payload = json.RawMessage(payload)
		blocks = append(blocks, b)
	}
	return blocks, rows.Err()
}

func (r *PlanRepo) List(ctx context.Context, f app.PlanFilter) ([]app.PlanSummary, error) {
	var (
		conditions []string
		args       []any
	)
	if f.SourceID != "" {
		conditions = append(conditions, "p.source_id = ?")
		args = append(args, f.SourceID)
	}
	if len(f.Statuses) > 0 {
		placeholders := make([]string, len(f.Statuses))
		for i, s := range f.Statuses {
			placeholders[i] = "?"
			args = append(args, string(s))
		}
		conditions = append(conditions, "p.status IN ("+strings.Join(placeholders, ",")+")")
	}
	if f.Query != "" {
		conditions = append(conditions, "LOWER(p.title) LIKE ?")
		args = append(args, "%"+strings.ToLower(f.Query)+"%")
	}
	if f.Archived {
		conditions = append(conditions, "p.archived_at IS NOT NULL")
	} else {
		conditions = append(conditions, "p.archived_at IS NULL")
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.source_id, s.name, p.title, p.status, p.created_by,
		       COALESCE(u.name, ''),
		       (SELECT COUNT(*) FROM plan_steps ps WHERE ps.plan_id = p.id),
		       (SELECT COUNT(*) FROM plan_blocks b WHERE b.plan_id = p.id AND b.type = 'open_question'),
		       (SELECT COUNT(*) FROM comments c WHERE c.plan_id = p.id AND c.resolved = 0),
		       COALESCE((SELECT ps.risk FROM plan_steps ps WHERE ps.plan_id = p.id
		                 ORDER BY CASE ps.risk WHEN 'high' THEN 3 WHEN 'med' THEN 2 ELSE 1 END DESC LIMIT 1), 'low'),
		       p.created_at, p.updated_at, p.archived_at
		FROM plans p
		JOIN sources s ON s.id = p.source_id
		LEFT JOIN users u ON u.id = p.created_by
		`+where+`
		ORDER BY p.updated_at DESC
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("listing plans: %w", err)
	}
	defer rows.Close()

	summaries := []app.PlanSummary{}
	for rows.Next() {
		var (
			s          app.PlanSummary
			status     string
			risk       string
			createdAt  string
			updatedAt  string
			archivedAt sql.NullString
		)
		if err := rows.Scan(&s.ID, &s.SourceID, &s.SourceName, &s.Title, &status, &s.CreatedBy,
			&s.CreatedByName, &s.StepCount, &s.OpenQuestions, &s.UnresolvedComments, &risk,
			&createdAt, &updatedAt, &archivedAt); err != nil {
			return nil, err
		}
		if s.ArchivedAt, err = parseNullableTime(archivedAt); err != nil {
			return nil, err
		}
		s.Status = plan.Status(status)
		s.HighestRisk = plan.Risk(risk)
		if s.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		if s.UpdatedAt, err = parseTime(updatedAt); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}

func nonNilList(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
