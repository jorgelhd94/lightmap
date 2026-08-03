package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

type ChangeRepo struct {
	db *DB
}

func NewChangeRepo(db *DB) *ChangeRepo { return &ChangeRepo{db: db} }

func (r *ChangeRepo) Append(ctx context.Context, changes []plan.Change) error {
	if len(changes) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("recording changes: %w", err)
	}
	defer tx.Rollback()

	for _, c := range changes {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO plan_changes (id, plan_id, kind, step_id, step_title, block_id, block_type, field, prev_value, next_value, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.ID, c.PlanID, string(c.Kind), c.StepID, c.StepTitle, c.BlockID, string(c.BlockType),
			c.Field, c.Before, c.After, formatTime(c.CreatedAt))
		if err != nil {
			return fmt.Errorf("recording change: %w", err)
		}
	}

	return tx.Commit()
}

func (r *ChangeRepo) Since(ctx context.Context, planID string, since *time.Time) ([]plan.Change, error) {
	query := `
		SELECT id, plan_id, kind, step_id, step_title, block_id, block_type, field, prev_value, next_value, created_at
		FROM plan_changes WHERE plan_id = ?`
	args := []any{planID}
	if since != nil {
		query += ` AND created_at > ?`
		args = append(args, formatTime(*since))
	}
	query += ` ORDER BY created_at, rowid`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing changes: %w", err)
	}
	defer rows.Close()

	changes := []plan.Change{}
	for rows.Next() {
		var c plan.Change
		var kind, blockType, createdAt string
		if err := rows.Scan(&c.ID, &c.PlanID, &kind, &c.StepID, &c.StepTitle, &c.BlockID,
			&blockType, &c.Field, &c.Before, &c.After, &createdAt); err != nil {
			return nil, fmt.Errorf("scanning change: %w", err)
		}
		c.Kind = plan.ChangeKind(kind)
		c.BlockType = plan.BlockType(blockType)
		if c.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		changes = append(changes, c)
	}

	return changes, rows.Err()
}
