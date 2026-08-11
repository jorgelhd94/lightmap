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

func at(hour int) time.Time { return time.Date(2026, 8, 3, hour, 0, 0, 0, time.UTC) }

func change(kind plan.ChangeKind, blockID string, when time.Time) plan.Change {
	return plan.Change{Kind: kind, BlockID: blockID, CreatedAt: when}
}

// The question the reviewer is asking is "did the agent touch what I pointed at?", and the change
// list already answers it. Deriving means the badge cannot disagree with what happened.
func TestACommentGoesOutdatedWhenItsBlockIsEditedAfterwards(t *testing.T) {
	c := comment(t, "Esto no cubre el caso de reembolso")
	c.BlockID = "b1"

	if c.Outdated([]plan.Change{change(plan.ChangeBlockEdited, "b1", at(9))}) {
		t.Error("an edit made before the comment was written is what the comment is about")
	}
	if c.Outdated([]plan.Change{change(plan.ChangeBlockEdited, "b2", at(11))}) {
		t.Error("another block moving says nothing about this comment")
	}
	if !c.Outdated([]plan.Change{change(plan.ChangeBlockEdited, "b1", at(11))}) {
		t.Error("the anchored block was edited after the comment; that is the whole signal")
	}
}

// A move keeps the words the reviewer answered, so it is not a reason to doubt the thread.
func TestReorderingABlockDoesNotOutdateItsComments(t *testing.T) {
	c := comment(t, "De acuerdo con esto")
	c.BlockID = "b1"

	if c.Outdated([]plan.Change{change(plan.ChangeBlockReordered, "b1", at(11))}) {
		t.Error("a block that only moved still says the same thing")
	}
	for _, kind := range []plan.ChangeKind{plan.ChangeBlockRemoved, plan.ChangeBlockRetyped} {
		if !c.Outdated([]plan.Change{change(kind, "b1", at(11))}) {
			t.Errorf("%s leaves the comment pointing at something else", kind)
		}
	}
}

// Resolving is the agent saying what it changed, so the edit that follows is the answer, not drift.
func TestAResolvedCommentIsNeverOutdated(t *testing.T) {
	c := comment(t, "Falta el guard")
	c.BlockID = "b1"
	if err := c.Resolve("Guard anadido", at(12)); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if c.Outdated([]plan.Change{change(plan.ChangeBlockEdited, "b1", at(13))}) {
		t.Error("a closed thread has nothing left to go stale")
	}
}

// Rewording a remark re-anchors it to the text on screen at that moment.
func TestEditingACommentReanchorsIt(t *testing.T) {
	c := comment(t, "Falta el guard")
	c.BlockID = "b1"
	edits := []plan.Change{change(plan.ChangeBlockEdited, "b1", at(11))}

	if !c.Outdated(edits) {
		t.Fatal("the block was edited after the comment")
	}
	if err := c.Edit("Sigue faltando el guard", at(12)); err != nil {
		t.Fatalf("Edit: %v", err)
	}
	if c.Outdated(edits) {
		t.Error("the reviewer rewrote the remark against the new text, so it is current again")
	}
}

// A comment on the plan as a whole has no block to go stale under it.
func TestAPlanWideCommentIsNeverOutdated(t *testing.T) {
	c := comment(t, "Falta contexto")
	if c.Outdated([]plan.Change{change(plan.ChangeBlockEdited, "b1", at(11))}) {
		t.Error("a plan-wide comment is not anchored to any block")
	}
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
