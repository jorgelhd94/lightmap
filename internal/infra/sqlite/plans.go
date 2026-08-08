package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

type PlanRepo struct {
	db *DB
}

func NewPlanRepo(db *DB) *PlanRepo { return &PlanRepo{db: db} }

func (r *PlanRepo) Create(ctx context.Context, p *plan.Plan) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO plans (id, project_id, title, summary, language, status, created_by, agent_session,
			                   revision, decided_by, decided_at, archived_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, p.ProjectID, p.Title, p.Summary, p.Language, string(p.Status), p.CreatedBy, p.AgentSession,
			p.Revision, p.DecidedBy, formatNullableTime(p.DecidedAt), formatNullableTime(p.ArchivedAt),
			formatTime(p.CreatedAt), formatTime(p.UpdatedAt))
		if err != nil {
			return fmt.Errorf("inserting plan: %w", err)
		}
		return writeBlocks(ctx, tx, p)
	})
}

func (r *PlanRepo) Save(ctx context.Context, p *plan.Plan) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE plans SET project_id = ?, title = ?, summary = ?, language = ?, status = ?, revision = ?, decided_by = ?,
			                 decided_at = ?, archived_at = ?, updated_at = ?
			WHERE id = ?`,
			p.ProjectID, p.Title, p.Summary, p.Language, string(p.Status), p.Revision, p.DecidedBy, formatNullableTime(p.DecidedAt),
			formatNullableTime(p.ArchivedAt), formatTime(p.UpdatedAt), p.ID)
		if err != nil {
			return fmt.Errorf("updating plan: %w", err)
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return plan.ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM plan_blocks WHERE plan_id = ?`, p.ID); err != nil {
			return fmt.Errorf("clearing blocks: %w", err)
		}
		if err := writeBlocks(ctx, tx, p); err != nil {
			return err
		}
		return detachOrphanedComments(ctx, tx, p)
	})
}

func writeBlocks(ctx context.Context, tx *sql.Tx, p *plan.Plan) error {
	for _, b := range p.Blocks {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_blocks (id, plan_id, type, payload, position)
			VALUES (?, ?, ?, ?, ?)`,
			b.ID, p.ID, string(b.Type), string(b.Payload), b.Position); err != nil {
			return fmt.Errorf("inserting block %q: %w", b.ID, err)
		}
	}
	return nil
}

// A revision may replace the block a comment was anchored to; the comment survives, detached,
// because losing it would lose the feedback.
func detachOrphanedComments(ctx context.Context, tx *sql.Tx, p *plan.Plan) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE comments SET block_id = ''
		WHERE plan_id = ? AND block_id <> ''
		  AND block_id NOT IN (SELECT id FROM plan_blocks WHERE plan_id = ?)`, p.ID, p.ID); err != nil {
		return fmt.Errorf("detaching block comments: %w", err)
	}
	return nil
}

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
		SELECT id, project_id, title, summary, language, status, created_by, agent_session,
		       revision, decided_by, decided_at, archived_at, created_at, updated_at
		FROM plans WHERE id = ?`, id).
		Scan(&p.ID, &p.ProjectID, &p.Title, &p.Summary, &p.Language, &status, &p.CreatedBy, &p.AgentSession,
			&p.Revision, &p.DecidedBy, &decidedAt, &archivedAt, &createdAt, &updatedAt)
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

	if p.Blocks, err = r.loadBlocks(ctx, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlanRepo) loadBlocks(ctx context.Context, planID string) ([]plan.Block, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, type, payload, position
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
		if err := rows.Scan(&b.ID, &kind, &payload, &b.Position); err != nil {
			return nil, err
		}
		b.Type = plan.BlockType(kind)
		b.Payload = json.RawMessage(payload)
		blocks = append(blocks, b)
	}
	return blocks, rows.Err()
}

// The page and its total have to agree on what they are counting, so both read one builder.
func planWhere(f app.PlanFilter) (string, []any) {
	var (
		conditions []string
		args       []any
	)
	if f.ProjectID != "" {
		conditions = append(conditions, "p.project_id = ?")
		args = append(args, f.ProjectID)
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

	if len(conditions) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conditions, " AND "), args
}

func (r *PlanRepo) Count(ctx context.Context, f app.PlanFilter) (int, error) {
	where, args := planWhere(f)
	var total int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM plans p JOIN projects s ON s.id = p.project_id `+where, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("counting plans: %w", err)
	}
	return total, nil
}

// Counts is what the navigation needs: the shape of the queue without any of it being loaded.
func (r *PlanRepo) Counts(ctx context.Context, projectID string) (app.PlanCounts, error) {
	counts := app.PlanCounts{
		ByStatus:  map[plan.Status]int{},
		ByProject: map[string]int{},
	}

	scope, args := "", []any{}
	if projectID != "" {
		scope = " AND p.project_id = ?"
		args = append(args, projectID)
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.status, COUNT(*) FROM plans p
		WHERE p.archived_at IS NULL`+scope+` GROUP BY p.status`, args...)
	if err != nil {
		return counts, fmt.Errorf("counting by status: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return counts, err
		}
		counts.ByStatus[plan.Status(status)] = n
	}
	if err := rows.Err(); err != nil {
		return counts, err
	}

	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM plans p WHERE p.archived_at IS NOT NULL`+scope, args...).Scan(&counts.Archived)
	if err != nil {
		return counts, fmt.Errorf("counting archived: %w", err)
	}

	// The tiles are sums over the whole queue, so they cannot be added up from a page of it.
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM((SELECT COALESCE(SUM(json_array_length(b.payload, '$.questions')), 0)
			              FROM plan_blocks b WHERE b.plan_id = p.id AND b.type = 'open_question')), 0),
			COALESCE(SUM((SELECT COUNT(*) FROM comments c WHERE c.plan_id = p.id AND c.resolved = 0)), 0)
		FROM plans p WHERE p.archived_at IS NULL`+scope, args...).
		Scan(&counts.OpenQuestions, &counts.UnresolvedComments)
	if err != nil {
		return counts, fmt.Errorf("counting open work: %w", err)
	}

	// Every project, whatever the scope: this is what the switcher shows beside each name.
	byProject, err := r.db.QueryContext(ctx, `
		SELECT p.project_id, COUNT(*) FROM plans p WHERE p.archived_at IS NULL GROUP BY p.project_id`)
	if err != nil {
		return counts, fmt.Errorf("counting by project: %w", err)
	}
	defer byProject.Close()
	for byProject.Next() {
		var id string
		var n int
		if err := byProject.Scan(&id, &n); err != nil {
			return counts, err
		}
		counts.ByProject[id] = n
	}
	return counts, byProject.Err()
}

func (r *PlanRepo) List(ctx context.Context, f app.PlanFilter) ([]app.PlanSummary, error) {
	where, args := planWhere(f)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.project_id, s.name, p.title, p.status, p.created_by,
		       COALESCE(u.name, ''),
		       (SELECT COUNT(*) FROM plan_blocks b WHERE b.plan_id = p.id),
		       -- Questions, not blocks: one block holds a set of them, and the queue counts what
		       -- the reviewer still has to decide.
		       (SELECT COALESCE(SUM(json_array_length(b.payload, '$.questions')), 0)
		        FROM plan_blocks b WHERE b.plan_id = p.id AND b.type = 'open_question'),
		       (SELECT COUNT(*) FROM comments c WHERE c.plan_id = p.id AND c.resolved = 0),
		       -- The loudest callout in the plan, so a row can say "this one bites" unopened.
		       -- Only the two tones that warn about something qualify; info, decision and
		       -- success are not alarms and must not colour the queue.
		       (SELECT json_extract(b.payload, '$.tone') FROM plan_blocks b
		        WHERE b.plan_id = p.id AND b.type = 'callout'
		          AND json_extract(b.payload, '$.tone') IN ('danger', 'warning')
		        ORDER BY CASE json_extract(b.payload, '$.tone')
		                 WHEN 'danger' THEN 2 ELSE 1 END DESC LIMIT 1),
		       p.created_at, p.updated_at, p.archived_at
		FROM plans p
		JOIN projects s ON s.id = p.project_id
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
			alert      sql.NullString
			createdAt  string
			updatedAt  string
			archivedAt sql.NullString
		)
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.ProjectName, &s.Title, &status, &s.CreatedBy,
			&s.CreatedByName, &s.BlockCount, &s.OpenQuestions, &s.UnresolvedComments, &alert,
			&createdAt, &updatedAt, &archivedAt); err != nil {
			return nil, err
		}
		if s.ArchivedAt, err = parseNullableTime(archivedAt); err != nil {
			return nil, err
		}
		s.Status = plan.Status(status)
		if alert.Valid {
			tone := alert.String
			s.Alert = &tone
		}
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
