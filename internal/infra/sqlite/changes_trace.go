package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

type TraceChangeRepo struct{ db *DB }

func NewTraceChangeRepo(db *DB) *TraceChangeRepo { return &TraceChangeRepo{db: db} }

func (r *TraceChangeRepo) Append(ctx context.Context, changes []trace.Change) error {
	if len(changes) == 0 {
		return nil
	}
	return r.db.inTx(ctx, func(tx *sql.Tx) error { return appendChanges(ctx, tx, changes) })
}

func appendChanges(ctx context.Context, tx *sql.Tx, changes []trace.Change) error {
	for _, c := range changes {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO trace_changes (id, subject, subject_id, kind, ref, label, prev_value, next_value, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.ID, string(c.Subject), c.SubjectID, string(c.Kind), c.Ref, c.Label,
			c.Before, c.After, formatTime(c.CreatedAt))
		if err != nil {
			return fmt.Errorf("inserting change: %w", err)
		}
	}
	return nil
}

// Latest reports what the most recent recording changed, and nothing when it changed nothing.
// It is keyed on the moment of that recording rather than on the newest rows in the table: a
// re-trace that moved nothing would otherwise keep showing the batch before it for ever, which
// says the flow just changed when it did not.
func (r *TraceChangeRepo) Latest(ctx context.Context, subject trace.Subject, subjectID string, at time.Time) ([]trace.Change, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, subject, subject_id, kind, ref, label, prev_value, next_value, created_at
		FROM trace_changes WHERE subject = ? AND subject_id = ? AND created_at = ?
		ORDER BY rowid`, string(subject), subjectID, formatTime(at))
	if err != nil {
		return nil, fmt.Errorf("loading changes: %w", err)
	}
	defer rows.Close()

	out := []trace.Change{}
	for rows.Next() {
		var c trace.Change
		var subj, kind, createdAt string
		if err := rows.Scan(&c.ID, &subj, &c.SubjectID, &kind, &c.Ref, &c.Label,
			&c.Before, &c.After, &createdAt); err != nil {
			return nil, err
		}
		c.Subject, c.Kind = trace.Subject(subj), trace.Kind(kind)
		if c.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *TraceChangeRepo) Forget(ctx context.Context, subject trace.Subject, subjectID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM trace_changes WHERE subject = ? AND subject_id = ?`,
		string(subject), subjectID)
	return err
}
