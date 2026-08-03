package plan

import (
	"encoding/json"
	"strings"
	"testing"
)

func blockOf(t *testing.T, id string, stepID string, kind BlockType, payload string) Block {
	t.Helper()
	normalized, err := ValidateBlockPayload(kind, json.RawMessage(payload))
	if err != nil {
		t.Fatalf("%s payload: %v", kind, err)
	}
	return Block{ID: id, StepID: stepID, Type: kind, Payload: normalized}
}

func TestMarkdownRendersAWholePlan(t *testing.T) {
	p := &Plan{
		ID:       "p1",
		SourceID: "src-1",
		Title:    "Bloqueo parcial de balance",
		Summary:  "El balance completo se congela ante una sospecha. Queremos congelar solo el importe en disputa.",
		Language: "es",
		Status:   StatusInReview,
		Steps: []Step{
			{ID: "s1", Title: "Campo frozen_amount", Rationale: "El saldo disponible deja de ser el balance.", Risk: RiskHigh, Refs: []string{"internal/domain/account.go"}},
			{ID: "s2", ParentIDs: []string{"s1"}, Title: "Guard en WithdrawToPendingOut", Risk: RiskLow},
		},
		Blocks: []Block{
			blockOf(t, "b1", "", BlockOpenQuestion, `{"q":"¿El merchant debe ver la retención?","options":["Sí","No"],"recommended":"No"}`),
			blockOf(t, "b2", "", BlockDiagram, `{"source":"flowchart TD\n  A --> B","caption":"Flujo de retención"}`),
			blockOf(t, "b3", "s1", BlockNote, `{"text":"Migración aditiva, sin backfill."}`),
		},
	}

	got := p.Markdown("revo")
	want := strings.Join([]string{
		"---",
		"lightmap: plan",
		"id: p1",
		"source: revo",
		"status: in_review",
		"language: es",
		"---",
		"",
		"# Bloqueo parcial de balance",
		"",
		"El balance completo se congela ante una sospecha. Queremos congelar solo el importe en disputa.",
		"",
		"## Decisions",
		"",
		"<!-- lightmap block=b1 type=open_question -->",
		"> [!IMPORTANT]",
		"> **¿El merchant debe ver la retención?**",
		"> - Sí",
		"> - No _(recommended)_",
		"",
		"## Architecture",
		"",
		"<!-- lightmap block=b2 type=diagram -->",
		"```mermaid",
		"flowchart TD",
		"  A --> B",
		"```",
		"_Flujo de retención_",
		"",
		"## Steps",
		"",
		"<!-- lightmap step=s1 -->",
		"### 1. Campo frozen_amount",
		"",
		"`risk: high` · touches `internal/domain/account.go`",
		"",
		"El saldo disponible deja de ser el balance.",
		"",
		"<!-- lightmap block=b3 type=note -->",
		"Migración aditiva, sin backfill.",
		"",
		"<!-- lightmap step=s2 after=s1 -->",
		"### 2. Guard en WithdrawToPendingOut",
		"",
		"`risk: low` · after step 1",
		"",
	}, "\n")

	if got != want {
		t.Errorf("markdown mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestMarkdownRendersEveryBlockType(t *testing.T) {
	cases := []struct {
		kind    BlockType
		payload string
		want    []string
	}{
		{BlockNote, `{"text":"Una nota."}`, []string{"Una nota."}},
		{BlockRisk, `{"level":"high","text":"Dos payouts concurrentes."}`, []string{
			"> [!CAUTION]", "> **Risk: high**", "> Dos payouts concurrentes."}},
		{BlockCallout, `{"tone":"decision","title":"Elegido","text":"Columna nueva."}`, []string{
			"> [!IMPORTANT]", "> **Elegido**", "> Columna nueva."}},
		{BlockCallout, `{"tone":"warning","text":"Fuera de alcance."}`, []string{
			"> [!WARNING]", "> Fuera de alcance."}},
		{BlockDiagram, `{"source":"graph TD\n A-->B"}`, []string{"```mermaid", "graph TD", " A-->B", "```"}},
		{BlockCode, `{"language":"go","filename":"account.go","content":"func x() {}","annotations":[{"line":1,"note":"aquí"}]}`, []string{
			"`account.go`", "```go", "func x() {}", "```", "- line 1: aquí"}},
		{BlockDiff, `{"filename":"a.go","patch":"@@ -1 +1 @@\n-a\n+b"}`, []string{
			"`a.go`", "```diff", "@@ -1 +1 @@", "-a", "+b", "```"}},
		{BlockDataModel, `{"name":"accounts","fields":[{"name":"id","type":"uuid","pk":true},{"name":"owner","type":"uuid","fk":"users.id"}],"relations":[{"from":"accounts","to":"users","cardinality":"n:1"}],"notes":"Aditiva."}`, []string{
			"**accounts**",
			"| Field | Type | Required | Key | Notes |",
			"| --- | --- | --- | --- | --- |",
			"| id | uuid | yes | pk |  |",
			"| owner | uuid | no | fk → users.id |  |",
			"| accounts | users | n:1 |  |",
			"Aditiva."}},
		{BlockAPIContract, `{"method":"post","route":"/accounts/{id}/freeze","status":"202","auth":true,"summary":"Congela","parameters":[{"name":"amount","in":"body","type":"int64","required":true,"description":"céntimos"}],"responses":[{"status":"202","description":"aceptado"}]}`, []string{
			"**POST** `/accounts/{id}/freeze` → 202 · auth required",
			"Congela",
			"| Parameter | In | Type | Required | Description |",
			"| amount | body | int64 | yes | céntimos |",
			"| Status | Description |",
			"| 202 | aceptado |"}},
		{BlockFileMap, `{"create":["a.go"],"modify":["b.go"],"delete":["c.go"]}`, []string{
			"- create `a.go`", "- modify `b.go`", "- delete `c.go`"}},
		{BlockFileTree, `{"root":"internal","entries":[{"path":"domain/account.go","kind":"file","note":"aquí"},{"path":"infra","kind":"dir"}]}`, []string{
			"```text", "internal/", "  domain/account.go  # aquí", "  infra/", "```"}},
		{BlockFlowRef, `{"entry":"HandleFreeze","depth":2}`, []string{"Flow from `HandleFreeze`, depth 2"}},
		{BlockOpenQuestion, `{"q":"¿A o B?","options":["A","B"],"recommended":"A","answer":"B, por coste"}`, []string{
			"> [!IMPORTANT]", "> **¿A o B?**", "> - A _(recommended)_", "> - B", "> **Answer:** B, por coste"}},
	}

	for _, c := range cases {
		t.Run(string(c.kind)+"/"+c.payload[:min(20, len(c.payload))], func(t *testing.T) {
			block := blockOf(t, "bx", "", c.kind, c.payload)
			got := renderBlockMarkdown(block)
			for _, line := range c.want {
				if !strings.Contains(got, line) {
					t.Errorf("missing %q in:\n%s", line, got)
				}
			}
		})
	}
}

func TestMarkdownEscapesNothingInsideFences(t *testing.T) {
	block := blockOf(t, "b1", "", BlockCode, "{\"language\":\"md\",\"content\":\"```\\nnested\\n```\"}")

	// A fence inside the content would close ours, so the outer fence has to grow.
	got := renderBlockMarkdown(block)
	if !strings.Contains(got, "````md") || !strings.HasSuffix(strings.TrimSpace(got), "````") {
		t.Errorf("nested fence not escaped by a longer fence:\n%s", got)
	}
}
