package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/flow"
	"github.com/jorgelhd94/lightmap/internal/domain/trace"
)

type FlowRepo struct{ db *DB }

func NewFlowRepo(db *DB) *FlowRepo { return &FlowRepo{db: db} }

func (r *FlowRepo) Create(ctx context.Context, f *flow.Flow) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO flows (id, project_id, process_id, key, name, entry, summary, gaps, commit_sha, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			f.ID, f.ProjectID, f.ProcessID, f.Key, f.Name, f.Entry, f.Summary, f.Gaps, f.Commit,
			formatTime(f.CreatedAt), formatTime(f.UpdatedAt))
		if err != nil {
			return fmt.Errorf("inserting flow: %w", err)
		}
		return r.writeGraph(ctx, tx, f)
	})
}

func (r *FlowRepo) writeGraph(ctx context.Context, tx *sql.Tx, f *flow.Flow) error {
	for i, n := range f.Nodes {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO flow_nodes (id, flow_id, key, kind, label, detail, file, symbol, line, service, position)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			n.ID, f.ID, n.Key, string(n.Kind), n.Label, n.Detail, n.File, n.Symbol, n.Line, n.Service, i)
		if err != nil {
			return fmt.Errorf("inserting node: %w", err)
		}
	}
	for i, e := range f.Edges {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO flow_edges (id, flow_id, from_node, to_node, label, kind, position)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("%s-e%d", f.ID, i), f.ID, e.From, e.To, e.Label, string(e.Kind), i)
		if err != nil {
			return fmt.Errorf("inserting edge: %w", err)
		}
	}
	return nil
}

// Replace re-records a flow in place. The id survives, so every link to it and every transition
// naming it keeps working — which is the whole reason this exists rather than a delete and a
// create, and is what the reader lost the last time a trace was corrected.
func (r *FlowRepo) Replace(ctx context.Context, f *flow.Flow, changes []trace.Change) error {
	return r.db.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE flows SET process_id = ?, key = ?, name = ?, entry = ?, summary = ?, gaps = ?,
			                 commit_sha = ?, updated_at = ?
			WHERE id = ?`,
			f.ProcessID, f.Key, f.Name, f.Entry, f.Summary, f.Gaps, f.Commit, formatTime(f.UpdatedAt), f.ID)
		if err != nil {
			return fmt.Errorf("updating flow: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return app.ErrFlowNotFound
		}

		for _, table := range []string{"flow_nodes", "flow_edges"} {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE flow_id = ?", f.ID); err != nil {
				return fmt.Errorf("clearing %s: %w", table, err)
			}
		}
		if err := r.writeGraph(ctx, tx, f); err != nil {
			return err
		}
		return appendChanges(ctx, tx, changes)
	})
}

func (r *FlowRepo) Get(ctx context.Context, id string) (*flow.Flow, error) {
	var f flow.Flow
	var createdAt, updatedAt string

	err := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, process_id, key, name, entry, summary, gaps, commit_sha, created_at, updated_at
		FROM flows WHERE id = ?`, id).
		Scan(&f.ID, &f.ProjectID, &f.ProcessID, &f.Key, &f.Name, &f.Entry, &f.Summary, &f.Gaps, &f.Commit, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, app.ErrFlowNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading flow: %w", err)
	}
	if f.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if f.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return nil, err
	}

	if f.Nodes, err = r.nodes(ctx, id); err != nil {
		return nil, err
	}
	if f.Edges, err = r.edges(ctx, id); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FlowRepo) nodes(ctx context.Context, flowID string) ([]flow.Node, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, key, kind, label, detail, file, symbol, line, service
		FROM flow_nodes WHERE flow_id = ? ORDER BY position`, flowID)
	if err != nil {
		return nil, fmt.Errorf("loading nodes: %w", err)
	}
	defer rows.Close()

	nodes := []flow.Node{}
	for rows.Next() {
		var n flow.Node
		var kind string
		if err := rows.Scan(&n.ID, &n.Key, &kind, &n.Label, &n.Detail, &n.File, &n.Symbol, &n.Line, &n.Service); err != nil {
			return nil, err
		}
		n.Kind = flow.Kind(kind)
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}

func (r *FlowRepo) edges(ctx context.Context, flowID string) ([]flow.Edge, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT from_node, to_node, label, kind FROM flow_edges WHERE flow_id = ? ORDER BY position`, flowID)
	if err != nil {
		return nil, fmt.Errorf("loading edges: %w", err)
	}
	defer rows.Close()

	edges := []flow.Edge{}
	for rows.Next() {
		var e flow.Edge
		var kind string
		if err := rows.Scan(&e.From, &e.To, &e.Label, &kind); err != nil {
			return nil, err
		}
		e.Kind = flow.EdgeKind(kind)
		edges = append(edges, e)
	}
	return edges, rows.Err()
}

// List answers the picker: enough of each flow to choose one, without loading any graph.
func (r *FlowRepo) List(ctx context.Context, projectID string) ([]app.FlowSummary, error) {
	query := `
		SELECT f.id, f.project_id, f.process_id, f.key, f.name, f.entry, f.updated_at,
		       (SELECT COUNT(*) FROM flow_nodes n WHERE n.flow_id = f.id)
		FROM flows f`
	args := []any{}
	if projectID != "" {
		query += ` WHERE f.project_id = ?`
		args = append(args, projectID)
	}
	query += ` ORDER BY f.updated_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing flows: %w", err)
	}
	defer rows.Close()

	out := []app.FlowSummary{}
	for rows.Next() {
		var s app.FlowSummary
		var updatedAt string
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.ProcessID, &s.Key, &s.Name, &s.Entry, &updatedAt, &s.NodeCount); err != nil {
			return nil, err
		}
		if s.UpdatedAt, err = parseTime(updatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *FlowRepo) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM flows WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting flow: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return app.ErrFlowNotFound
	}
	return nil
}
