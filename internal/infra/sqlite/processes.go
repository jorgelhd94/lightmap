package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/process"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

type ProcessRepo struct{ db *DB }

func NewProcessRepo(db *DB) *ProcessRepo { return &ProcessRepo{db: db} }

func (r *ProcessRepo) Create(ctx context.Context, p *process.Process) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO processes (id, project_id, name, entity, summary, commit_sha, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, p.ProjectID, p.Name, p.Entity, p.Summary, p.Commit,
			formatTime(p.CreatedAt), formatTime(p.UpdatedAt))
		if err != nil {
			return fmt.Errorf("inserting process: %w", err)
		}

		return r.writeGraph(ctx, tx, p)
	})
}

func (r *ProcessRepo) writeGraph(ctx context.Context, tx *sql.Tx, p *process.Process) error {
	for i, s := range p.States {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO process_states (id, process_id, key, name, kind, detail, file, symbol, line, position)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s.ID, p.ID, s.Key, s.Name, string(s.Kind), s.Detail, s.File, s.Symbol, s.Line, i); err != nil {
			return fmt.Errorf("inserting state: %w", err)
		}
	}
	for i, t := range p.Transitions {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO process_transitions
				(id, process_id, from_state, to_state, trigger, detail, flow_key, file, symbol, line, unwired, position)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("%s-t%d", p.ID, i), p.ID, t.From, t.To, t.Trigger, t.Detail, t.Flow,
			t.File, t.Symbol, t.Line, t.Unwired, i); err != nil {
			return fmt.Errorf("inserting transition: %w", err)
		}
	}
	return nil
}

// Replace re-records a lifecycle in place, keeping its id so the flows that belong to it and the
// links into it survive the correction.
func (r *ProcessRepo) Replace(ctx context.Context, p *process.Process, changes []trace.Change) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE processes SET name = ?, entity = ?, summary = ?, commit_sha = ?, updated_at = ?
			WHERE id = ?`,
			p.Name, p.Entity, p.Summary, p.Commit, formatTime(p.UpdatedAt), p.ID)
		if err != nil {
			return fmt.Errorf("updating process: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return app.ErrProcessNotFound
		}

		for _, table := range []string{"process_states", "process_transitions"} {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE process_id = ?", p.ID); err != nil {
				return fmt.Errorf("clearing %s: %w", table, err)
			}
		}
		if err := r.writeGraph(ctx, tx, p); err != nil {
			return err
		}
		return appendChanges(ctx, tx, changes)
	})
}

func (r *ProcessRepo) Get(ctx context.Context, id string) (*process.Process, error) {
	var p process.Process
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, name, entity, summary, commit_sha, created_at, updated_at
		FROM processes WHERE id = ?`, id).
		Scan(&p.ID, &p.ProjectID, &p.Name, &p.Entity, &p.Summary, &p.Commit, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, app.ErrProcessNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading process: %w", err)
	}
	if p.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if p.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return nil, err
	}

	if p.States, err = r.states(ctx, id); err != nil {
		return nil, err
	}
	if p.Transitions, err = r.transitions(ctx, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProcessRepo) states(ctx context.Context, processID string) ([]process.State, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, key, name, kind, detail, file, symbol, line
		FROM process_states WHERE process_id = ? ORDER BY position`, processID)
	if err != nil {
		return nil, fmt.Errorf("loading states: %w", err)
	}
	defer rows.Close()

	states := []process.State{}
	for rows.Next() {
		var s process.State
		var kind string
		if err := rows.Scan(&s.ID, &s.Key, &s.Name, &kind, &s.Detail, &s.File, &s.Symbol, &s.Line); err != nil {
			return nil, err
		}
		s.Kind = process.StateKind(kind)
		states = append(states, s)
	}
	return states, rows.Err()
}

func (r *ProcessRepo) transitions(ctx context.Context, processID string) ([]process.Transition, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT from_state, to_state, trigger, detail, flow_key, file, symbol, line, unwired
		FROM process_transitions WHERE process_id = ? ORDER BY position`, processID)
	if err != nil {
		return nil, fmt.Errorf("loading transitions: %w", err)
	}
	defer rows.Close()

	moves := []process.Transition{}
	for rows.Next() {
		var t process.Transition
		if err := rows.Scan(&t.From, &t.To, &t.Trigger, &t.Detail, &t.Flow,
			&t.File, &t.Symbol, &t.Line, &t.Unwired); err != nil {
			return nil, err
		}
		moves = append(moves, t)
	}
	return moves, rows.Err()
}

func (r *ProcessRepo) List(ctx context.Context, projectID string) ([]app.ProcessSummary, error) {
	query := `
		SELECT p.id, p.project_id, p.name, p.entity, p.updated_at,
		       (SELECT COUNT(*) FROM process_states s WHERE s.process_id = p.id),
		       (SELECT COUNT(*) FROM flows f WHERE f.process_id = p.id)
		FROM processes p`
	args := []any{}
	if projectID != "" {
		query += ` WHERE p.project_id = ?`
		args = append(args, projectID)
	}
	query += ` ORDER BY p.updated_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing processes: %w", err)
	}
	defer rows.Close()

	out := []app.ProcessSummary{}
	for rows.Next() {
		var s app.ProcessSummary
		var updatedAt string
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Name, &s.Entity, &updatedAt, &s.StateCount, &s.FlowCount); err != nil {
			return nil, err
		}
		if s.UpdatedAt, err = parseTime(updatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ProcessRepo) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM processes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting process: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return app.ErrProcessNotFound
	}
	return nil
}
