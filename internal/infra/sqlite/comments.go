package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/app"
	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

type CommentRepo struct {
	db *DB
}

func NewCommentRepo(db *DB) *CommentRepo { return &CommentRepo{db: db} }

const commentColumns = `id, plan_id, step_id, block_id, author_id, body, reply, resolved, created_at, resolved_at, edited_at`

func (r *CommentRepo) Add(ctx context.Context, c *plan.Comment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO comments (`+commentColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.PlanID, c.StepID, c.BlockID, c.AuthorID, c.Body, c.Reply, boolToInt(c.Resolved),
		formatTime(c.CreatedAt), formatNullableTime(c.ResolvedAt), formatNullableTime(c.EditedAt))
	if err != nil {
		return fmt.Errorf("inserting comment: %w", err)
	}
	return nil
}

func (r *CommentRepo) Get(ctx context.Context, id string) (*plan.Comment, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+commentColumns+` FROM comments WHERE id = ?`, id)

	c, err := scanComment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, plan.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading comment: %w", err)
	}
	return c, nil
}

func (r *CommentRepo) Save(ctx context.Context, c *plan.Comment) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE comments SET body = ?, reply = ?, resolved = ?, resolved_at = ?, edited_at = ? WHERE id = ?`,
		c.Body, c.Reply, boolToInt(c.Resolved), formatNullableTime(c.ResolvedAt),
		formatNullableTime(c.EditedAt), c.ID)
	if err != nil {
		return fmt.Errorf("updating comment: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return plan.ErrNotFound
	}
	return nil
}

func (r *CommentRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM comments WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting comment: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return plan.ErrNotFound
	}
	return nil
}

func (r *CommentRepo) List(ctx context.Context, f app.CommentFilter) ([]plan.Comment, error) {
	conditions := []string{"1 = 1"}
	var args []any

	if f.PlanID != "" {
		conditions = append(conditions, "plan_id = ?")
		args = append(args, f.PlanID)
	}
	if f.OnlyUnresolved {
		conditions = append(conditions, "resolved = 0")
	}
	if f.Since != nil {
		conditions = append(conditions, "created_at > ?")
		args = append(args, formatTime(*f.Since))
	}

	query := `SELECT ` + commentColumns + ` FROM comments WHERE ` +
		strings.Join(conditions, " AND ") + ` ORDER BY created_at, id`
	if f.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, f.Limit)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing comments: %w", err)
	}
	defer rows.Close()

	comments := []plan.Comment{}
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, *c)
	}
	return comments, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanComment(row rowScanner) (*plan.Comment, error) {
	var (
		c          plan.Comment
		resolved   int
		createdAt  string
		resolvedAt sql.NullString
		editedAt   sql.NullString
	)
	if err := row.Scan(&c.ID, &c.PlanID, &c.StepID, &c.BlockID, &c.AuthorID, &c.Body, &c.Reply,
		&resolved, &createdAt, &resolvedAt, &editedAt); err != nil {
		return nil, err
	}
	c.Resolved = resolved != 0

	var err error
	if c.CreatedAt, err = parseTime(createdAt); err != nil {
		return nil, err
	}
	if c.ResolvedAt, err = parseNullableTime(resolvedAt); err != nil {
		return nil, err
	}
	if c.EditedAt, err = parseNullableTime(editedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
