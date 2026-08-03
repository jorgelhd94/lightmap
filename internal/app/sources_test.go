package app

import (
	"context"
	"testing"

	"github.com/jorgelhd94/lightmap/internal/domain/source"
)

func sourceHarness() *SourceService {
	return NewSourceService(newMemSources(), newClock(), &seqIDs{})
}

func TestEnsureCreatesOnceAndResolvesAfterwards(t *testing.T) {
	svc := sourceHarness()
	ctx := context.Background()

	first, created, err := svc.Ensure(ctx, EnsureSourceInput{Name: "payments", Location: "git@github.com:acme/payments.git"})
	if err != nil || !created {
		t.Fatalf("first ensure should create: created=%v err=%v", created, err)
	}

	again, created, err := svc.Ensure(ctx, EnsureSourceInput{Name: "payments", Location: "https://github.com/acme/payments"})
	if err != nil {
		t.Fatalf("second ensure: %v", err)
	}
	if created || again.ID != first.ID {
		t.Fatalf("the same repository must resolve to the same source: created=%v %q vs %q", created, again.ID, first.ID)
	}
}

func TestEnsureFallsBackToTheNameWhenThereIsNoRemote(t *testing.T) {
	svc := sourceHarness()
	ctx := context.Background()

	first, _, err := svc.Ensure(ctx, EnsureSourceInput{Name: "lightmap"})
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	again, created, err := svc.Ensure(ctx, EnsureSourceInput{Name: "LightMap"})
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if created || again.ID != first.ID {
		t.Fatalf("a name differing only in case must not create a second source")
	}
}

func TestEnsureKeepsDifferentRepositoriesApart(t *testing.T) {
	svc := sourceHarness()
	ctx := context.Background()

	if _, _, err := svc.Ensure(ctx, EnsureSourceInput{Name: "payments", Location: "git@github.com:acme/payments.git"}); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	_, created, err := svc.Ensure(ctx, EnsureSourceInput{Name: "orders", Location: "git@github.com:acme/orders.git"})
	if err != nil || !created {
		t.Fatalf("a different repository must get its own source: created=%v err=%v", created, err)
	}
}

func TestEnsureRejectsAnEmptyName(t *testing.T) {
	if _, _, err := sourceHarness().Ensure(context.Background(), EnsureSourceInput{Location: "git@github.com:acme/payments.git"}); err == nil {
		t.Fatal("a source with no name must be rejected")
	}
}

func TestEnsureDefaultsToPlaceholderUntilAnIndexerClaimsIt(t *testing.T) {
	created, _, err := sourceHarness().Ensure(context.Background(), EnsureSourceInput{Name: "payments"})
	if err != nil {
		t.Fatalf("ensure: %v", err)
	}
	if created.Kind != source.KindPlaceholder {
		t.Fatalf("expected a placeholder source, got %q", created.Kind)
	}
}
