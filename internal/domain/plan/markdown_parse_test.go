package plan

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func everyBlockPlan(t *testing.T) *Plan {
	t.Helper()
	return &Plan{
		ID:        "p1",
		ProjectID: "src-1",
		Title:     "Bloqueo parcial de balance",
		Summary:   "El balance completo se congela ante una sospecha.\n\nQueremos congelar solo el importe en disputa.",
		Language:  "es",
		Status:    StatusInReview,
		Blocks: []Block{
			blockOf(t, "b01", BlockOpenQuestion, `{"questions":[{"q":"¿El merchant debe ver la retención?","options":["Sí","No"],"recommended":"No","chosen":["No"],"answer":"No, por ahora"},{"q":"¿Qué garantías necesita el payout?","options":["Idempotencia","Reintentos","Auditoría"],"multi":true,"chosen":["Idempotencia","Auditoría"]},{"q":"¿Algo más que aclarar?"}]}`),
			blockOf(t, "b02", BlockCallout, `{"tone":"decision","title":"Una columna","text":"Escalar en accounts.\n\nSegundo párrafo del callout."}`),
			blockOf(t, "b03", BlockNote, `{"text":"Migración aditiva, sin backfill."}`),
			blockOf(t, "b05", BlockDiagram, `{"source":"flowchart TD\n  A[\"uno\"] --> B[\"dos\"]","caption":"El flujo"}`),
			blockOf(t, "b07", BlockDataModel, `{"name":"accounts","fields":[{"name":"id","type":"uuid","pk":true},{"name":"owner","type":"uuid","fk":"users.id","notes":"dueño"}],"relations":[{"from":"accounts","to":"users","cardinality":"n:1","notes":"una cuenta"}],"notes":"Aditiva."}`),
			blockOf(t, "b08", BlockAPIContract, `{"method":"PUT","route":"/accounts/{id}/frozen-balance","summary":"Fija la retención","status":"202","auth":true,"parameters":[{"name":"amount","in":"body","type":"int64","required":true,"description":"céntimos"}],"responses":[{"status":"202","description":"aceptado"},{"status":"409","description":"conflicto"}]}`),
			blockOf(t, "b09", BlockFileTree, `{"root":"internal","entries":[{"path":"domain/account.go","kind":"file","note":"el accessor","change":"modify"},{"path":"domain/frozen.go","kind":"file","change":"add"},{"path":"legacy/retry.go","kind":"file","change":"delete"},{"path":"infra","kind":"dir"}]}`),
			blockOf(t, "b11", BlockCode, `{"language":"go","filename":"account.go","content":"func (a *Account) Available() int64 {\n\treturn a.Balance - a.Frozen\n}","annotations":[{"line":2,"note":"aquí"}]}`),
			blockOf(t, "b11a", BlockHeading, `{"level":2,"text":"El trabajo"}`),
			blockOf(t, "b11b", BlockListItem, `{"marker":"bullet","text":"Congelar solo el importe"}`),
			blockOf(t, "b11c", BlockListItem, `{"marker":"bullet","text":"Anidado bajo el anterior","indent":1}`),
			blockOf(t, "b11d", BlockListItem, `{"marker":"ordered","text":"Primero la migración"}`),
			blockOf(t, "b11e", BlockListItem, `{"marker":"todo","text":"Revisar el payout","checked":true}`),
			blockOf(t, "b11f", BlockQuote, `{"text":"El balance completo se congela.\nY nadie lo esperaba."}`),
			blockOf(t, "b11g", BlockDivider, `{}`),
			blockOf(t, "b12", BlockDiff, `{"filename":"schema.sql","patch":"@@ -1 +1,2 @@\n col1\n+col2"}`),
			blockOf(t, "b13", BlockNote, `{"text":"Nota del paso uno."}`),
		},
	}
}

func TestMarkdownRoundTripsEveryBlockType(t *testing.T) {
	original := everyBlockPlan(t)

	doc, err := ParseMarkdown(original.Markdown("ledger"))
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}

	if doc.PlanID != original.ID {
		t.Errorf("plan id = %q, want %q", doc.PlanID, original.ID)
	}
	if doc.Title != original.Title {
		t.Errorf("title = %q, want %q", doc.Title, original.Title)
	}
	if doc.Summary != original.Summary {
		t.Errorf("summary = %q, want %q", doc.Summary, original.Summary)
	}
	if doc.Language != original.Language {
		t.Errorf("language = %q, want %q", doc.Language, original.Language)
	}

	blocks := doc.Blocks

	if len(blocks) != len(original.Blocks) {
		t.Fatalf("blocks = %d, want %d\n%s", len(blocks), len(original.Blocks), original.Markdown("ledger"))
	}
	byID := map[string]Block{}
	for _, block := range original.Blocks {
		byID[block.ID] = block
	}
	for i, draft := range blocks {
		was, ok := byID[draft.id]
		if !ok {
			t.Errorf("block %d has unknown id %q", i, draft.id)
			continue
		}
		if draft.Type != was.Type {
			t.Errorf("block %s = %s, want %s", draft.id, draft.Type, was.Type)
		}
		normalized, err := ValidateBlockPayload(draft.Type, draft.Payload)
		if err != nil {
			t.Errorf("block %s does not validate: %v\npayload: %s", draft.id, err, draft.Payload)
			continue
		}
		if !equalJSON(t, normalized, was.Payload) {
			t.Errorf("block %s payload\n got: %s\nwant: %s", draft.id, normalized, was.Payload)
		}
	}
}

func TestADiagramCaptionKeepsTheUnderscoresThatAreItsOwn(t *testing.T) {
	// A caption is plain text, so the italics the renderer wraps it in are the only ones to peel
	// off. Stripping every underscore at the edges rewrites a caption that ends in an identifier.
	p := &Plan{
		ID: "p1", ProjectID: "src-1", Title: "Reintentos", Status: StatusDraft,
		Blocks: []Block{
			blockOf(t, "b1", BlockDiagram, `{"source":"flowchart TD\n  A --> B","caption":"ordena por next_run_at_"}`),
		},
	}

	doc, err := ParseMarkdown(p.Markdown("ledger"))
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}

	var got struct {
		Caption string `json:"caption"`
	}
	if err := json.Unmarshal(doc.Blocks[0].Payload, &got); err != nil {
		t.Fatalf("decoding payload: %v", err)
	}
	if got.Caption != "ordena por next_run_at_" {
		t.Errorf("caption = %q, want it back exactly as it went in", got.Caption)
	}
}

func equalJSON(t *testing.T, a, b json.RawMessage) bool {
	t.Helper()
	var left, right any
	if err := json.Unmarshal(a, &left); err != nil {
		t.Fatalf("decoding %s: %v", a, err)
	}
	if err := json.Unmarshal(b, &right); err != nil {
		t.Fatalf("decoding %s: %v", b, err)
	}
	return jsonEqual(left, right)
}

func jsonEqual(a, b any) bool {
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return string(left) == string(right)
}

func TestParseTreatsLooseProseAsOneNotePerParagraph(t *testing.T) {
	doc, err := ParseMarkdown(strings.Join([]string{
		"---", "lightmap: plan", "id: p1", "---", "",
		"# Título", "", "El resumen.", "",
		"## Context", "",
		"Un párrafo que el humano escribió.", "",
		"Y otro distinto.", "",
	}, "\n"))
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	blocks := doc.Blocks

	// The "## Context" heading is a block of its own now, so it leads the two notes.
	if len(blocks) != 3 || blocks[0].Type != BlockHeading {
		t.Fatalf("blocks = %d, want a heading then one note per paragraph: %+v", len(blocks), blocks)
	}
	blocks = blocks[1:]
	for i, want := range []string{"Un párrafo que el humano escribió.", "Y otro distinto."} {
		if blocks[i].Type != BlockNote {
			t.Errorf("block %d type = %s, want note", i, blocks[i].Type)
		}
		if blocks[i].id != "" {
			t.Errorf("block %d kept an id %q; new prose has none yet", i, blocks[i].id)
		}
		if !strings.Contains(string(blocks[i].Payload), want) {
			t.Errorf("block %d = %s, want %q", i, blocks[i].Payload, want)
		}
	}
}

func TestParseRejectsADocumentItCannotAnchor(t *testing.T) {
	for name, text := range map[string]string{
		"no frontmatter": "# Título\n\nTexto.\n",
		"no plan id":     "---\nlightmap: plan\n---\n\n# Título\n",
		"no title":       "---\nlightmap: plan\nid: p1\n---\n\nTexto suelto.\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseMarkdown(text); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestApplyDocumentKeepsIDsAndRecordsOnlyWhatMoved(t *testing.T) {
	before := everyBlockPlan(t)
	after := before.Clone()

	text := before.Markdown("ledger")
	text = strings.Replace(text, "Migración aditiva, sin backfill.", "Migración aditiva, revisada.", 1)

	doc, err := ParseMarkdown(text)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	if err := after.ApplyDocument(doc, mintedIDs(), time.Unix(20, 0)); err != nil {
		t.Fatalf("ApplyDocument: %v", err)
	}

	changes := Diff(before, after, time.Unix(0, 0), fixedIDs())
	change := onlyChange(t, changes)
	if change.Kind != ChangeBlockEdited || change.BlockID != "b03" {
		t.Errorf("change = %+v, want block_edited on b03", change)
	}
}
