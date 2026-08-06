package plan_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
)

func comment(t *testing.T, body string) *plan.Comment {
	t.Helper()
	c, err := plan.NewComment(plan.NewCommentParams{
		ID:       "c1",
		PlanID:   "p1",
		AuthorID: "u1",
		Body:     body,
		Now:      time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("NewComment: %v", err)
	}
	return c
}

func TestEditRewritesTheBodyAndStamps(t *testing.T) {
	c := comment(t, "Cambiar esto")
	edited := time.Date(2026, 8, 3, 11, 0, 0, 0, time.UTC)

	if err := c.Edit("  Cambiar el nombre del campo  ", edited); err != nil {
		t.Fatalf("Edit: %v", err)
	}
	if c.Body != "Cambiar el nombre del campo" {
		t.Errorf("body = %q, want the trimmed new text", c.Body)
	}
	if c.EditedAt == nil || !c.EditedAt.Equal(edited) {
		t.Errorf("EditedAt = %v, want %v", c.EditedAt, edited)
	}
}

func TestEditIsNotStampedWhenTheTextIsUnchanged(t *testing.T) {
	c := comment(t, "Cambiar esto")

	if err := c.Edit("Cambiar esto", time.Now()); err != nil {
		t.Fatalf("Edit: %v", err)
	}
	if c.EditedAt != nil {
		t.Errorf("EditedAt = %v, want nil: saving the same text is not an edit", c.EditedAt)
	}
}

func TestEditRejectsEmptyAndOversizedBodies(t *testing.T) {
	for name, body := range map[string]string{
		"empty":     "   ",
		"oversized": strings.Repeat("x", plan.MaxCommentLen+1),
	} {
		t.Run(name, func(t *testing.T) {
			c := comment(t, "original")
			err := c.Edit(body, time.Now())

			var fieldErr *plan.FieldError
			if !errors.As(err, &fieldErr) || fieldErr.Field != "body" {
				t.Fatalf("Edit(%s) error = %v, want a field error on body", name, err)
			}
			if c.Body != "original" {
				t.Errorf("body = %q, want the original text kept", c.Body)
			}
		})
	}
}

// The reply is what an agent owes for closing feedback, and that is the agent's contract to keep,
// not the model's: a reviewer withdrawing their own remark has nothing to report.
func TestAResolveWithoutAReplyIsAllowedAndStillCloses(t *testing.T) {
	c := comment(t, "Da igual, había leído mal")
	now := time.Date(2026, 8, 3, 12, 0, 0, 0, time.UTC)

	if err := c.Resolve("", now); err != nil {
		t.Fatalf("Resolve with no reply: %v", err)
	}
	if !c.Resolved || c.ResolvedAt == nil {
		t.Errorf("resolved = %v, resolvedAt = %v, want a closed thread", c.Resolved, c.ResolvedAt)
	}
	if c.Reply != "" {
		t.Errorf("reply = %q, want it left empty rather than invented", c.Reply)
	}
	if c.CanEdit() {
		t.Error("CanEdit() = true: closing freezes the thread whether or not it was answered")
	}
}

func TestResolvingTwiceIsRefused(t *testing.T) {
	c := comment(t, "Cambiar esto")
	if err := c.Resolve("Hecho", time.Now()); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if err := c.Resolve("Otra vez", time.Now()); err == nil {
		t.Error("expected the second Resolve to be refused")
	}
}

// A reply answers the exact words it was written against, so a closed thread is frozen.
func TestAResolvedCommentCanNoLongerBeEditedOrDeleted(t *testing.T) {
	c := comment(t, "Cambiar esto")
	if err := c.Resolve("Renamed the field", time.Now()); err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	if c.CanEdit() {
		t.Error("CanEdit() = true on a resolved comment")
	}
	if err := c.Edit("otra cosa", time.Now()); !errors.Is(err, plan.ErrCommentResolved) {
		t.Errorf("Edit error = %v, want ErrCommentResolved", err)
	}
	if c.Body != "Cambiar esto" {
		t.Errorf("body = %q, want the original text kept", c.Body)
	}
}

func TestAnUnresolvedCommentCanBeEditedAndDeleted(t *testing.T) {
	if !comment(t, "Cambiar esto").CanEdit() {
		t.Error("CanEdit() = false on an unresolved comment")
	}
}
