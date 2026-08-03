package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"

	"github.com/jorgelhd94/lighten/internal/app"
	"github.com/jorgelhd94/lighten/internal/domain/plan"
	"github.com/jorgelhd94/lighten/internal/domain/source"
)

// runSeed fills an empty database with the design-doc example so the plan
// viewer can be looked at without wiring an agent first.
func runSeed(args []string) error {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	sourceName := fs.String("source", "payments", "name of the demo source")

	cfg, err := loadConfig(fs, args)
	if err != nil {
		return err
	}
	svc, err := wire(cfg)
	if err != nil {
		return err
	}
	defer svc.db.Close()

	ctx := context.Background()

	reviewer, err := svc.users.EnsureUser(ctx, cfg.localLogin, "Local reviewer", "")
	if err != nil {
		return err
	}
	agent, err := svc.users.EnsureUser(ctx, "claude-code", "Claude Code", "")
	if err != nil {
		return err
	}

	src, err := svc.sources.GetByName(ctx, *sourceName)
	if errors.Is(err, source.ErrNotFound) {
		src, err = source.New(source.NewParams{
			ID:       svc.ids.NewID(),
			Kind:     source.KindPlaceholder,
			Name:     *sourceName,
			Location: "seeded for the plan viewer demo",
			Now:      svc.clock.Now(),
		})
		if err != nil {
			return err
		}
		if err := svc.sources.Create(ctx, src); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	idempotency, err := svc.plans.CreatePlan(ctx, app.CreatePlanInput{
		SourceID: src.ID,
		Title:    "Add idempotency to POST /payments",
		Summary:  "Retries currently double-charge. Make the endpoint safe to replay with a client-supplied key.",
		Steps: []plan.StepDraft{
			{
				ID: "s1", Title: "idempotency_keys table", Risk: plan.RiskLow,
				Rationale: "Stores the key, the request hash and the recorded response.",
				Refs:      []string{"internal/storage/schema.go", "internal/storage/migrations"},
			},
			{
				ID: "s2", ParentIDs: []string{"s1"}, Title: "Idempotency middleware", Risk: plan.RiskMedium,
				Rationale: "Looks the key up before the handler runs and replays the stored response on a hit.",
				Refs:      []string{"internal/http/middleware.go"},
			},
			{
				ID: "s3", ParentIDs: []string{"s2"}, Title: "Wire it into the payments route", Risk: plan.RiskHigh,
				Rationale: "The only step that changes live behaviour of a money path.",
				Refs:      []string{"internal/http/routes.go", "internal/payments/handler.go"},
			},
			{
				ID: "s4", ParentIDs: []string{"s1"}, Title: "Expiry sweeper", Risk: plan.RiskLow,
				Rationale: "Keeps the table from growing without bound.",
				Refs:      []string{"internal/jobs/sweeper.go"},
			},
		},
		Blocks: []plan.BlockDraft{
			{
				StepID: "s1", Type: plan.BlockDataModel,
				Payload: json.RawMessage(`{"name":"idempotency_keys","fields":[{"name":"key","type":"text","pk":true,"notes":"client supplied"},{"name":"account_id","type":"text","pk":true,"fk":"accounts.id"},{"name":"request_hash","type":"text","required":true,"notes":"rejects key reuse with a different body"},{"name":"response_body","type":"blob"},{"name":"status_code","type":"integer"},{"name":"created_at","type":"timestamptz","required":true}],"relations":[{"from":"idempotency_keys","to":"accounts","cardinality":"n:1"},{"from":"payments","to":"idempotency_keys","cardinality":"1:1","notes":"a replayed key returns the original payment"}],"notes":"Composite primary key **(account_id, key)**; the sweeper drives off ` + "`created_at`" + `."}`),
			},
			{
				StepID: "s1", Type: plan.BlockFileMap,
				Payload: json.RawMessage(`{"create":["internal/storage/migrations/0007_idempotency_keys.sql"],"modify":["internal/storage/schema.go"]}`),
			},
			{
				StepID: "s2", Type: plan.BlockOpenQuestion,
				Payload: json.RawMessage(`{"q":"Key TTL: **24h fixed** or configurable per client?","options":["24h fixed","configurable per client","configurable, capped at 7d"],"recommended":"configurable, capped at 7d"}`),
			},
			{
				StepID: "s2", Type: plan.BlockCode,
				Payload: json.RawMessage(`{"language":"go","filename":"internal/http/middleware.go","content":"func Idempotency(keys storage.KeyStore) func(http.Handler) http.Handler {\n\treturn func(next http.Handler) http.Handler {\n\t\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n\t\t\tkey := r.Header.Get(\"Idempotency-Key\")\n\t\t\tif key == \"\" {\n\t\t\t\tnext.ServeHTTP(w, r)\n\t\t\t\treturn\n\t\t\t}\n\t\t\thash := hashBody(r)\n\t\t\tif stored, ok := keys.Lookup(r.Context(), key); ok {\n\t\t\t\tif stored.RequestHash != hash {\n\t\t\t\t\thttp.Error(w, \"key reused with a different payload\", http.StatusConflict)\n\t\t\t\t\treturn\n\t\t\t\t}\n\t\t\t\treplay(w, stored)\n\t\t\t\treturn\n\t\t\t}\n\t\t\tnext.ServeHTTP(recorder{w, keys, key, hash}, r)\n\t\t})\n\t}\n}","annotations":[{"line":5,"note":"no key means the old behaviour"},{"line":11,"note":"this comparison is the whole safety property"}]}`),
			},
			{
				StepID: "s3", Type: plan.BlockDiagram,
				Payload: json.RawMessage(`{"kind":"mermaid","caption":"Replay path versus first-write path.","source":"sequenceDiagram\n    participant C as Client\n    participant M as Idempotency MW\n    participant H as Payments handler\n    participant L as Ledger\n    C->>M: POST /payments (Idempotency-Key)\n    M->>M: lookup key\n    alt key already stored\n        M-->>C: 200 replay stored response\n    else first request\n        M->>H: forward\n        H->>L: Commit(charge)\n        L-->>H: receipt\n        H-->>M: 201 created\n        M->>M: store response\n        M-->>C: 201 created\n    end"}`),
			},
			{
				StepID: "s3", Type: plan.BlockAPIContract,
				Payload: json.RawMessage(`{"method":"POST","route":"/payments","summary":"Create a payment","status":"201","auth":true,"parameters":[{"name":"Idempotency-Key","in":"header","type":"string","required":true,"description":"Unique per account; replaying it returns the original response"},{"name":"amount_cents","in":"body","type":"integer","required":true},{"name":"currency","in":"body","type":"string","required":true,"description":"ISO 4217"}],"responses":[{"status":"201","description":"Payment created","example":"{\n  \"id\": \"pay_9f2\",\n  \"status\": \"succeeded\",\n  \"amount_cents\": 4200\n}"},{"status":"200","description":"Replay of a previous request with the same key"},{"status":"409","description":"Key reused with a different payload"}]}`),
			},
			{
				StepID: "s3", Type: plan.BlockDiff,
				Payload: json.RawMessage(`{"filename":"internal/http/routes.go","patch":"@@ -42,7 +42,9 @@ func Routes(deps Deps) http.Handler {\n \tr := chi.NewRouter()\n \tr.Use(middleware.RequestID)\n \n-\tr.Post(\"/payments\", deps.Payments.Create)\n+\tr.Route(\"/payments\", func(r chi.Router) {\n+\t\tr.Use(Idempotency(deps.Keys))\n+\t\tr.Post(\"/\", deps.Payments.Create)\n+\t})\n \n \treturn r\n }"}`),
			},
			{
				StepID: "s3", Type: plan.BlockFlowRef,
				Payload: json.RawMessage(`{"entry":"POST /payments","depth":3}`),
			},
			{
				StepID: "s3", Type: plan.BlockRisk,
				Payload: json.RawMessage(`{"level":"high","text":"A wrong key comparison turns a retry into a second charge."}`),
			},
			{
				StepID: "s4", Type: plan.BlockFileTree,
				Payload: json.RawMessage(`{"root":"internal","entries":[{"path":"jobs","kind":"dir"},{"path":"jobs/sweeper.go","note":"new"},{"path":"jobs/sweeper_test.go","note":"new"},{"path":"storage","kind":"dir"},{"path":"storage/keys.go","note":"DeleteExpired"}]}`),
			},
			{
				Type:    plan.BlockCallout,
				Payload: json.RawMessage(`{"tone":"decision","title":"Committed direction","text":"Store the key **server-side keyed by account**, not by API token. Tokens rotate; accounts do not, and a rotation must not turn a retry into a second charge."}`),
			},
			{
				Type:    plan.BlockCallout,
				Payload: json.RawMessage(`{"tone":"warning","title":"Out of scope for now","text":"Cross-region replication of the key table, and idempotency for ` + "`POST /refunds`" + `. Both can land later without changing this schema."}`),
			},
			{
				Type:    plan.BlockNote,
				Payload: json.RawMessage(`{"text":"Roll out behind the ` + "`payments.idempotency`" + ` flag, off by default."}`),
			},
		},
		CreatedBy:    agent.ID,
		AgentSession: "seed-session",
		Publish:      true,
	})
	if err != nil {
		return err
	}

	if _, err := svc.plans.AddComment(ctx, app.AddCommentInput{
		PlanID: idempotency.ID, StepID: "s2", AuthorID: reviewer.ID,
		Body: "TTL has to be configurable per client — enterprise accounts replay much later than 24h.",
	}); err != nil {
		return err
	}
	if _, err := svc.plans.AddComment(ctx, app.AddCommentInput{
		PlanID: idempotency.ID, StepID: "s3", AuthorID: reviewer.ID,
		Body: "Add the rollback path here: what happens to in-flight requests when the flag is turned off?",
	}); err != nil {
		return err
	}
	if _, err := svc.plans.Decide(ctx, idempotency.ID, app.DecisionRequestChanges, reviewer.ID); err != nil {
		return err
	}

	drafted, err := svc.plans.CreatePlan(ctx, app.CreatePlanInput{
		SourceID: src.ID,
		Title:    "Split the ledger writer out of the payments handler",
		Summary:  "The handler currently owns both HTTP concerns and ledger invariants.",
		Steps: []plan.StepDraft{
			{ID: "s1", Title: "Extract LedgerWriter interface", Risk: plan.RiskLow, Refs: []string{"internal/payments/handler.go"}},
			{ID: "s2", ParentIDs: []string{"s1"}, Title: "Move commit logic behind it", Risk: plan.RiskMedium},
		},
		Blocks: []plan.BlockDraft{
			{StepID: "s1", Type: plan.BlockOpenQuestion, Payload: json.RawMessage(`{"q":"Should the interface live in the payments package or in ledger?"}`)},
		},
		CreatedBy:    agent.ID,
		AgentSession: "seed-session",
	})
	if err != nil {
		return err
	}

	approved, err := svc.plans.CreatePlan(ctx, app.CreatePlanInput{
		SourceID: src.ID,
		Title:    "Raise the webhook delivery timeout to 30s",
		Steps: []plan.StepDraft{
			{ID: "s1", Title: "Bump the context timeout", Risk: plan.RiskLow, Refs: []string{"internal/webhooks/client.go"}},
		},
		CreatedBy:    agent.ID,
		AgentSession: "seed-session",
		Publish:      true,
	})
	if err != nil {
		return err
	}
	if _, err := svc.plans.Decide(ctx, approved.ID, app.DecisionApprove, reviewer.ID); err != nil {
		return err
	}

	// Written in Spanish on purpose: the plan is prose for the reviewer, so it
	// follows the language they speak, while identifiers and paths stay as they
	// are in the codebase. The chrome around it stays English either way.
	translated, err := svc.plans.CreatePlan(ctx, app.CreatePlanInput{
		SourceID: src.ID,
		Title:    "Reintentar los webhooks con retroceso exponencial",
		Summary:  "Una caída del receptor pierde eventos hoy. Guardamos el intento y lo reprogramamos con **jitter** para no sincronizar todos los reintentos.",
		Language: "es",
		Steps: []plan.StepDraft{
			{
				ID: "s1", Title: "Tabla de intentos de entrega", Risk: plan.RiskLow,
				Rationale: "Guarda el evento, el número de intento y cuándo toca el siguiente.",
				Refs:      []string{"internal/webhooks/store.go"},
			},
			{
				ID: "s2", ParentIDs: []string{"s1"}, Title: "Planificador con retroceso", Risk: plan.RiskMedium,
				Rationale: "Relee lo vencido y reintenta. El `jitter` evita que mil webhooks salgan a la vez.",
				Refs:      []string{"internal/webhooks/scheduler.go"},
			},
		},
		Blocks: []plan.BlockDraft{
			{
				Type:    plan.BlockCallout,
				Payload: json.RawMessage(`{"tone":"decision","title":"Dirección elegida","text":"Reintentos **en la base de datos**, no en memoria. Un reinicio del proceso no puede perder entregas pendientes."}`),
			},
			{
				StepID: "s2", Type: plan.BlockOpenQuestion,
				Payload: json.RawMessage(`{"q":"¿Cuántos reintentos antes de darlo por muerto?","options":["5 intentos","8 intentos","hasta 24 horas"],"recommended":"hasta 24 horas"}`),
			},
			{
				StepID: "s1", Type: plan.BlockDataModel,
				Payload: json.RawMessage(`{"name":"webhook_attempts","fields":[{"name":"id","type":"text","pk":true},{"name":"event_id","type":"text","required":true,"fk":"webhook_events.id"},{"name":"attempt","type":"integer","required":true,"notes":"empieza en 1"},{"name":"next_run_at","type":"timestamptz","required":true,"notes":"el planificador ordena por aquí"}],"notes":"Los nombres de columna se quedan en inglés: son identificadores del código."}`),
			},
		},
		CreatedBy:    agent.ID,
		AgentSession: "seed-session",
		Publish:      true,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Seeded source %q with 4 plans:\n", src.Name)
	fmt.Printf("  %s  changes_requested  %s\n", idempotency.ID, idempotency.Title)
	fmt.Printf("  %s  draft              %s\n", drafted.ID, drafted.Title)
	fmt.Printf("  %s  approved           %s\n", approved.ID, approved.Title)
	fmt.Printf("  %s  in_review    [es]  %s\n", translated.ID, translated.Title)
	fmt.Printf("\nOpen %s/plans/%s\n", cfg.baseURL, idempotency.ID)
	return nil
}
