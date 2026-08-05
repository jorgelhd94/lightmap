package plan

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidBlockPayloadsAreNormalized(t *testing.T) {
	cases := []struct {
		name    string
		kind    BlockType
		payload string
		expect  map[string]any
	}{
		{
			name:    "open question keeps its options",
			kind:    BlockOpenQuestion,
			payload: `{"q":"Key TTL: 24h or configurable per client?","options":["24h","configurable"]}`,
			expect:  map[string]any{"q": "Key TTL: 24h or configurable per client?"},
		},
		{
			name:    "flow ref defaults depth",
			kind:    BlockFlowRef,
			payload: `{"entry":"POST /payments"}`,
			expect:  map[string]any{"entry": "POST /payments", "depth": float64(DefaultFlowDepth)},
		},
		{
			name:    "api contract upper cases the method",
			kind:    BlockAPIContract,
			payload: `{"method":"post","route":"/payments"}`,
			expect:  map[string]any{"method": "POST", "route": "/payments"},
		},
		{
			name:    "file map keeps groups",
			kind:    BlockFileMap,
			payload: `{"create":["internal/storage/schema.go"],"modify":[],"delete":[]}`,
			expect:  nil,
		},
		{
			name:    "risk",
			kind:    BlockRisk,
			payload: `{"level":"med","text":"Double charge under retry"}`,
			expect:  map[string]any{"level": "med"},
		},
		{
			name:    "note",
			kind:    BlockNote,
			payload: `{"text":"Ledger owns the invariant"}`,
			expect:  map[string]any{"text": "Ledger owns the invariant"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ValidateBlockPayload(c.kind, json.RawMessage(c.payload))
			if err != nil {
				t.Fatalf("expected valid payload, got %v", err)
			}
			var decoded map[string]any
			if err := json.Unmarshal(got, &decoded); err != nil {
				t.Fatalf("normalized payload is not an object: %v", err)
			}
			for k, want := range c.expect {
				if decoded[k] != want {
					t.Errorf("field %q = %#v, want %#v", k, decoded[k], want)
				}
			}
		})
	}
}

func TestVisualBlockPayloadsAreAccepted(t *testing.T) {
	cases := []struct {
		name    string
		kind    BlockType
		payload string
		expect  map[string]any
	}{
		{
			name:    "diagram defaults to mermaid",
			kind:    BlockDiagram,
			payload: `{"source":"graph TD; A-->B;"}`,
			expect:  map[string]any{"kind": "mermaid"},
		},
		{
			name:    "code with annotations",
			kind:    BlockCode,
			payload: `{"language":"go","filename":"internal/http/middleware.go","content":"func Idempotency() {}","annotations":[{"line":1,"note":"entry point"}]}`,
			expect:  map[string]any{"language": "go"},
		},
		{
			name:    "code without a language",
			kind:    BlockCode,
			payload: `{"content":"SELECT 1"}`,
			expect:  map[string]any{"language": "text"},
		},
		{
			name:    "diff",
			kind:    BlockDiff,
			payload: `{"filename":"a.go","patch":"@@ -1 +1 @@\n-old\n+new"}`,
			expect:  map[string]any{"filename": "a.go"},
		},
		{
			name:    "data model normalizes required",
			kind:    BlockDataModel,
			payload: `{"name":"idempotency_keys","fields":[{"name":"key","type":"text","required":true},{"name":"response","type":"blob"}]}`,
			expect:  map[string]any{"name": "idempotency_keys"},
		},
		{
			name:    "file tree",
			kind:    BlockFileTree,
			payload: `{"root":"internal","entries":[{"path":"storage/schema.go","kind":"file","note":"new table"},{"path":"http"}]}`,
			expect:  map[string]any{"root": "internal"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ValidateBlockPayload(c.kind, json.RawMessage(c.payload))
			if err != nil {
				t.Fatalf("expected valid payload, got %v", err)
			}
			var decoded map[string]any
			if err := json.Unmarshal(got, &decoded); err != nil {
				t.Fatalf("normalized payload is not an object: %v", err)
			}
			for k, want := range c.expect {
				if decoded[k] != want {
					t.Errorf("field %q = %#v, want %#v", k, decoded[k], want)
				}
			}
		})
	}
}

func TestDataModelCarriesKeysAndRelations(t *testing.T) {
	payload := `{"name":"comments","fields":[
		{"name":"id","type":"uuid","required":true,"pk":true},
		{"name":"post_id","type":"uuid","required":true,"fk":"posts.id"},
		{"name":"parent_id","type":"uuid","fk":"comments.id"}
	]}`

	got, err := ValidateBlockPayload(BlockDataModel, json.RawMessage(payload))
	if err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}

	var decoded struct {
		Fields []struct {
			Name     string `json:"name"`
			PK       bool   `json:"pk"`
			FK       string `json:"fk"`
			Required bool   `json:"required"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("normalized payload does not decode: %v", err)
	}
	if !decoded.Fields[0].PK {
		t.Error("primary key flag was dropped")
	}
	if decoded.Fields[1].FK != "posts.id" {
		t.Errorf("foreign key = %q, want posts.id", decoded.Fields[1].FK)
	}
	if decoded.Fields[2].Required {
		t.Error("parent_id should stay optional")
	}
}

func TestPrimaryKeyIsImplicitlyRequired(t *testing.T) {
	// A nullable primary key is not a thing; normalizing here keeps every
	// renderer from having to special-case it.
	got, err := ValidateBlockPayload(BlockDataModel,
		json.RawMessage(`{"name":"t","fields":[{"name":"id","type":"uuid","pk":true}]}`))
	if err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatal(err)
	}
	fields, _ := decoded["fields"].([]any)
	field, _ := fields[0].(map[string]any)
	if field["required"] != true {
		t.Errorf("expected a primary key to be required, got %#v", field["required"])
	}
}

func TestApiContractCarriesAStatusCode(t *testing.T) {
	got, err := ValidateBlockPayload(BlockAPIContract,
		json.RawMessage(`{"method":"post","route":"/payments","status":"201"}`))
	if err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["status"] != "201" {
		t.Errorf("status = %#v, want 201", decoded["status"])
	}
}

func TestOversizedFieldMetadataIsRejected(t *testing.T) {
	long := strings.Repeat("x", 200)
	cases := []struct {
		name    string
		kind    BlockType
		payload string
	}{
		{"foreign key reference too long", BlockDataModel,
			`{"name":"t","fields":[{"name":"a","type":"uuid","fk":"` + long + `"}]}`},
		{"status code too long", BlockAPIContract,
			`{"method":"GET","route":"/x","status":"` + long + `"}`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ValidateBlockPayload(c.kind, json.RawMessage(c.payload)); err == nil {
				t.Fatal("expected the payload to be rejected")
			}
		})
	}
}

func TestDiagramRejectsNonMermaidKinds(t *testing.T) {
	// Rendering agent-authored HTML or scripts is exactly what the typed-block
	// design exists to prevent.
	for _, kind := range []string{"html", "svg", "script"} {
		payload := `{"kind":"` + kind + `","source":"<b>x</b>"}`
		if _, err := ValidateBlockPayload(BlockDiagram, json.RawMessage(payload)); err == nil {
			t.Errorf("expected diagram kind %q to be rejected", kind)
		}
	}
}

func TestInvalidVisualBlockPayloadsAreRejected(t *testing.T) {
	cases := []struct {
		name    string
		kind    BlockType
		payload string
	}{
		{"diagram without source", BlockDiagram, `{"kind":"mermaid"}`},
		{"code without content", BlockCode, `{"language":"go"}`},
		{"code annotation on a non-positive line", BlockCode, `{"content":"x","annotations":[{"line":0,"note":"?"}]}`},
		{"code annotation without a note", BlockCode, `{"content":"x","annotations":[{"line":2}]}`},
		{"diff without a patch", BlockDiff, `{"filename":"a.go"}`},
		{"diff without a filename", BlockDiff, `{"patch":"@@"}`},
		{"data model without fields", BlockDataModel, `{"name":"users","fields":[]}`},
		{"data model field without a type", BlockDataModel, `{"name":"users","fields":[{"name":"id"}]}`},
		{"file tree without entries", BlockFileTree, `{"root":"internal","entries":[]}`},
		{"file tree entry with an unknown kind", BlockFileTree, `{"entries":[{"path":"a","kind":"symlink"}]}`},
		{"file tree entry with an unknown change", BlockFileTree, `{"entries":[{"path":"a","change":"rename"}]}`},
		{"list item with an unknown marker", BlockListItem, `{"marker":"roman","text":"x"}`},
		{"list item indented past the limit", BlockListItem, `{"text":"x","indent":9}`},
		{"list item with a negative indent", BlockListItem, `{"text":"x","indent":-1}`},
		{"list item with no text", BlockListItem, `{"marker":"todo"}`},
		{"quote with no text", BlockQuote, `{}`},
		{"divider carrying a field", BlockDivider, `{"text":"x"}`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ValidateBlockPayload(c.kind, json.RawMessage(c.payload)); err == nil {
				t.Fatal("expected the payload to be rejected")
			}
		})
	}
}

func TestAllBlockTypesValidateTheirOwnPayload(t *testing.T) {
	// Guards the registry: a type added to AllBlockTypes without a validation
	// arm would silently accept anything.
	for _, kind := range AllBlockTypes() {
		// A divider is a rule between two parts of the document, so "{}" is the only payload it
		// ever has. It is the one type with nothing to require.
		if kind == BlockDivider {
			continue
		}
		if _, err := ValidateBlockPayload(kind, json.RawMessage(`{}`)); err == nil {
			t.Errorf("block type %q accepted an empty payload", kind)
		}
	}
}

func TestInvalidBlockPayloadsAreRejected(t *testing.T) {
	cases := []struct {
		name    string
		kind    BlockType
		payload string
	}{
		{"unknown block type", BlockType("mermaid"), `{}`},
		{"open question without q", BlockOpenQuestion, `{}`},
		{"open question with blank q", BlockOpenQuestion, `{"q":"   "}`},
		{"flow ref without entry", BlockFlowRef, `{"depth":2}`},
		{"flow ref with depth out of range", BlockFlowRef, `{"entry":"main","depth":99}`},
		{"flow ref with negative depth", BlockFlowRef, `{"entry":"main","depth":-1}`},
		{"api contract without route", BlockAPIContract, `{"method":"GET"}`},
		{"api contract with unknown method", BlockAPIContract, `{"method":"FETCH","route":"/x"}`},
		{"empty file map", BlockFileMap, `{"create":[],"modify":[],"delete":[]}`},
		{"risk with unknown level", BlockRisk, `{"level":"catastrophic","text":"boom"}`},
		{"risk without text", BlockRisk, `{"level":"high"}`},
		{"note without text", BlockNote, `{}`},
		{"unknown field", BlockNote, `{"text":"x","colour":"red"}`},
		{"payload is not an object", BlockNote, `"just a string"`},
		{"payload is malformed json", BlockNote, `{`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ValidateBlockPayload(c.kind, json.RawMessage(c.payload)); err == nil {
				t.Fatal("expected the payload to be rejected")
			}
		})
	}
}
