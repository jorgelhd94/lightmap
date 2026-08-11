package plan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

type BlockType string

const (
	BlockOpenQuestion BlockType = "open_question"
	BlockAPIContract  BlockType = "api_contract"
	BlockNote         BlockType = "note"
	BlockDiagram      BlockType = "diagram"
	BlockCode         BlockType = "code"
	BlockDiff         BlockType = "diff"
	BlockDataModel    BlockType = "data_model"
	BlockFileTree     BlockType = "file_tree"
	BlockCallout      BlockType = "callout"
	BlockHeading      BlockType = "heading"
	BlockListItem     BlockType = "list_item"
	BlockQuote        BlockType = "quote"
	BlockDivider      BlockType = "divider"
)

// A heading is structure, not prose, so it carries the title budget rather than the prose one.
// Level 1 is the plan title, which lives outside the body, so the document starts at 2.
var headingLevels = map[int]bool{2: true, 3: true, 4: true}

// One item is one block, so a reviewer can comment on a single bullet. The list around it is
// derived from the run of items that follow each other, the way a section is derived from a
// heading — which is also why an ordered item stores no number.
var listMarkers = map[string]bool{"bullet": true, "ordered": true, "todo": true}

// Deeper than this is an outline, not a list, and it stops being scannable.
const MaxListIndent = 5

// CalloutTone drives the colour of the rail down the side of a callout.
var calloutTones = map[string]bool{
	"info": true, "decision": true, "warning": true, "danger": true, "success": true,
}

var parameterLocations = map[string]bool{
	"body": true, "query": true, "path": true, "header": true, "cookie": true,
}

const (
	MaxTextLen = 4000

	// A reviewer scans rather than reads, so prose carries a budget and structure does not.
	MaxProseLen = 900
	// A callout is the one line they must not miss. Given the note's budget it becomes a
	// highlighted paragraph, which is the thing it exists to avoid.
	MaxCalloutLen = 280
	// The context for a question is in the blocks above it; this is the decision itself.
	MaxQuestionLen = 200

	MaxSourceLen   = 20000
	MaxFields      = 100
	MaxTreeEntries = 200
	MaxAnnotations = 50
)

func AllBlockTypes() []BlockType {
	return []BlockType{
		BlockOpenQuestion, BlockAPIContract, BlockNote,
		BlockDiagram, BlockCode, BlockDiff, BlockDataModel, BlockFileTree, BlockCallout,
		BlockHeading, BlockListItem, BlockQuote, BlockDivider,
	}
}

var contractMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true,
	"HEAD": true, "OPTIONS": true, "GRPC": true, "KAFKA": true,
}

type question struct {
	Question    string   `json:"q"`
	Options     []string `json:"options,omitempty"`
	Recommended string   `json:"recommended,omitempty"`
	// Whether more than one option may be picked. Meaningless without options, and cleared there.
	Multi bool `json:"multi,omitempty"`
	// The options the reviewer picked, kept apart from the words they wrote: a reviewer may do
	// both, and the agent should not have to take a sentence apart to find the decision.
	Chosen []string `json:"chosen,omitempty"`
	Answer string   `json:"answer,omitempty"`
}

// One block is a set of questions, so everything a reviewer must decide before the plan can move
// arrives in one place rather than scattered through the document.
type openQuestionPayload struct {
	Questions []question `json:"questions"`
}

type apiParameter struct {
	Name        string `json:"name"`
	In          string `json:"in,omitempty"`
	Type        string `json:"type,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
}

type apiResponse struct {
	Status      string `json:"status"`
	Description string `json:"description,omitempty"`
	Example     string `json:"example,omitempty"`
}

type apiContractPayload struct {
	Method     string         `json:"method"`
	Route      string         `json:"route"`
	Summary    string         `json:"summary,omitempty"`
	Status     string         `json:"status,omitempty"`
	Auth       bool           `json:"auth,omitempty"`
	Parameters []apiParameter `json:"parameters,omitempty"`
	Responses  []apiResponse  `json:"responses,omitempty"`
	Request    string         `json:"request,omitempty"`
	Response   string         `json:"response,omitempty"`
}

type headingPayload struct {
	Level int    `json:"level"`
	Text  string `json:"text"`
}

type calloutPayload struct {
	Tone  string `json:"tone"`
	Title string `json:"title,omitempty"`
	Text  string `json:"text"`
}

type dataRelation struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Cardinality string `json:"cardinality"`
	Notes       string `json:"notes,omitempty"`
}

type notePayload struct {
	Text string `json:"text"`
}

type quotePayload struct {
	Text string `json:"text"`
}

type listItemPayload struct {
	Marker  string `json:"marker"`
	Text    string `json:"text"`
	Checked bool   `json:"checked,omitempty"`
	Indent  int    `json:"indent,omitempty"`
}

// A divider carries nothing: it is a rule between two parts of the document.
type dividerPayload struct{}

// DiagramMermaid is the only accepted diagram dialect.
const DiagramMermaid = "mermaid"

type diagramPayload struct {
	Kind    string `json:"kind"`
	Source  string `json:"source"`
	Caption string `json:"caption,omitempty"`
}

type codeAnnotation struct {
	Line int    `json:"line"`
	Note string `json:"note"`
}

type codePayload struct {
	Language    string           `json:"language"`
	Filename    string           `json:"filename,omitempty"`
	Content     string           `json:"content"`
	Annotations []codeAnnotation `json:"annotations,omitempty"`
}

type diffPayload struct {
	Filename string `json:"filename"`
	Patch    string `json:"patch"`
}

type dataModelField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
	PK       bool   `json:"pk,omitempty"`
	FK       string `json:"fk,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

const MaxRefLen = 120

type dataModelPayload struct {
	Name      string           `json:"name"`
	Fields    []dataModelField `json:"fields"`
	Relations []dataRelation   `json:"relations,omitempty"`
	Notes     string           `json:"notes,omitempty"`
}

type fileTreeEntry struct {
	Path string `json:"path"`
	Kind string `json:"kind,omitempty"`
	Note string `json:"note,omitempty"`
	// What happens to the file: it is what makes a tree a change rather than a listing.
	Change string `json:"change,omitempty"`
}

var fileChanges = map[string]bool{"add": true, "modify": true, "delete": true}

type fileTreePayload struct {
	Root    string          `json:"root,omitempty"`
	Entries []fileTreeEntry `json:"entries"`
}

// normalizeQuestion trims one question of a set and refuses a pick that is not on offer. `at`
// names it in the error, so a malformed set says which of its questions is wrong.
func normalizeQuestion(q *question, at string) error {
	q.Question = strings.TrimSpace(q.Question)
	if err := requireProse(at+".q", q.Question, MaxQuestionLen); err != nil {
		return err
	}

	q.Options = trimList(q.Options)
	q.Recommended = strings.TrimSpace(q.Recommended)
	if q.Recommended != "" && !slices.Contains(q.Options, q.Recommended) {
		return newFieldError(at+".recommended", "must be one of the listed options", nil)
	}

	// A question with nothing to pick from is answered in words, so neither flag survives it.
	if len(q.Options) == 0 {
		q.Multi, q.Chosen = false, nil
	}
	q.Chosen = trimList(q.Chosen)
	for i, choice := range q.Chosen {
		if !slices.Contains(q.Options, choice) {
			return newFieldError(fmt.Sprintf("%s.chosen[%d]", at, i), "must be one of the listed options", nil)
		}
	}
	if !q.Multi && len(q.Chosen) > 1 {
		return newFieldError(at+".chosen", "holds more than one option; set multi to allow that", nil)
	}

	q.Answer = strings.TrimSpace(q.Answer)
	return nil
}

// ValidateBlockPayload rejects anything the UI could not render and returns the normalised payload.
func ValidateBlockPayload(kind BlockType, raw json.RawMessage) (json.RawMessage, error) {
	switch kind {
	case BlockOpenQuestion:
		p, err := decodePayload[openQuestionPayload](raw)
		if err != nil {
			return nil, err
		}
		if len(p.Questions) == 0 {
			return nil, newFieldError("questions", "must ask at least one question", nil)
		}
		for i := range p.Questions {
			if err := normalizeQuestion(&p.Questions[i], fmt.Sprintf("questions[%d]", i)); err != nil {
				return nil, err
			}
		}
		return encodePayload(p)

	case BlockAPIContract:
		p, err := decodePayload[apiContractPayload](raw)
		if err != nil {
			return nil, err
		}
		p.Method = strings.ToUpper(strings.TrimSpace(p.Method))
		if !contractMethods[p.Method] {
			return nil, newFieldError("method", "must be a known HTTP verb, GRPC or KAFKA", nil)
		}
		p.Route = strings.TrimSpace(p.Route)
		if err := requireText("route", p.Route); err != nil {
			return nil, err
		}
		p.Status = strings.TrimSpace(p.Status)
		if len(p.Status) > 40 {
			return nil, newFieldError("status", "must be a short status code such as 201", nil)
		}
		p.Summary = strings.TrimSpace(p.Summary)
		if len(p.Summary) > MaxTextLen {
			return nil, newFieldError("summary", fmt.Sprintf("must be at most %d characters", MaxTextLen), nil)
		}
		if len(p.Parameters) > MaxFields {
			return nil, newFieldError("parameters", fmt.Sprintf("must be at most %d entries", MaxFields), nil)
		}
		for i := range p.Parameters {
			p.Parameters[i].Name = strings.TrimSpace(p.Parameters[i].Name)
			if p.Parameters[i].Name == "" {
				return nil, newFieldError(fmt.Sprintf("parameters[%d].name", i), "must not be empty", nil)
			}
			p.Parameters[i].In = strings.ToLower(strings.TrimSpace(p.Parameters[i].In))
			if p.Parameters[i].In == "" {
				p.Parameters[i].In = "body"
			}
			if !parameterLocations[p.Parameters[i].In] {
				return nil, newFieldError(fmt.Sprintf("parameters[%d].in", i),
					"must be body, query, path, header or cookie", nil)
			}
			p.Parameters[i].Type = strings.TrimSpace(p.Parameters[i].Type)
			p.Parameters[i].Description = strings.TrimSpace(p.Parameters[i].Description)
		}
		if len(p.Responses) > MaxFields {
			return nil, newFieldError("responses", fmt.Sprintf("must be at most %d entries", MaxFields), nil)
		}
		for i := range p.Responses {
			p.Responses[i].Status = strings.TrimSpace(p.Responses[i].Status)
			if p.Responses[i].Status == "" {
				return nil, newFieldError(fmt.Sprintf("responses[%d].status", i), "must not be empty", nil)
			}
			p.Responses[i].Description = strings.TrimSpace(p.Responses[i].Description)
			p.Responses[i].Example = strings.TrimRight(p.Responses[i].Example, "\n\t ")
			if len(p.Responses[i].Example) > MaxSourceLen {
				return nil, newFieldError(fmt.Sprintf("responses[%d].example", i),
					fmt.Sprintf("must be at most %d characters", MaxSourceLen), nil)
			}
		}
		p.Request = strings.TrimSpace(p.Request)
		p.Response = strings.TrimSpace(p.Response)
		return encodePayload(p)

	case BlockHeading:
		p, err := decodePayload[headingPayload](raw)
		if err != nil {
			return nil, err
		}
		if p.Level == 0 {
			p.Level = 2
		}
		if !headingLevels[p.Level] {
			return nil, newFieldError("level", "must be 2 or 3; level 1 is the plan title", nil)
		}
		p.Text = strings.TrimSpace(p.Text)
		switch {
		case p.Text == "":
			return nil, newFieldError("text", "must not be empty", nil)
		case utf8.RuneCountInString(p.Text) > MaxHeadingLen:
			return nil, newFieldError("text", fmt.Sprintf(
				"must be at most %d characters and this is %d; a heading is a label, not a sentence",
				MaxHeadingLen, utf8.RuneCountInString(p.Text)), nil)
		}
		return encodePayload(p)

	case BlockCallout:
		p, err := decodePayload[calloutPayload](raw)
		if err != nil {
			return nil, err
		}
		p.Tone = strings.ToLower(strings.TrimSpace(p.Tone))
		if p.Tone == "" {
			p.Tone = "info"
		}
		if !calloutTones[p.Tone] {
			return nil, newFieldError("tone", "must be info, decision, warning, danger or success", nil)
		}
		p.Title = strings.TrimSpace(p.Title)
		p.Text = strings.TrimSpace(p.Text)
		if err := requireProse("text", p.Text, MaxCalloutLen); err != nil {
			return nil, err
		}
		return encodePayload(p)

	case BlockNote:
		p, err := decodePayload[notePayload](raw)
		if err != nil {
			return nil, err
		}
		p.Text = strings.TrimSpace(p.Text)
		if err := requireProse("text", p.Text, MaxProseLen); err != nil {
			return nil, err
		}
		return encodePayload(p)

	case BlockQuote:
		p, err := decodePayload[quotePayload](raw)
		if err != nil {
			return nil, err
		}
		p.Text = strings.TrimSpace(p.Text)
		if err := requireProse("text", p.Text, MaxProseLen); err != nil {
			return nil, err
		}
		return encodePayload(p)

	case BlockListItem:
		p, err := decodePayload[listItemPayload](raw)
		if err != nil {
			return nil, err
		}
		p.Marker = strings.ToLower(strings.TrimSpace(p.Marker))
		if p.Marker == "" {
			p.Marker = "bullet"
		}
		if !listMarkers[p.Marker] {
			return nil, newFieldError("marker", "must be bullet, ordered or todo", nil)
		}
		// Only a todo can be ticked, so a stray flag is dropped rather than kept where nothing reads it.
		if p.Marker != "todo" {
			p.Checked = false
		}
		if p.Indent < 0 || p.Indent > MaxListIndent {
			return nil, newFieldError("indent", fmt.Sprintf("must be between 0 and %d", MaxListIndent), nil)
		}
		p.Text = strings.TrimSpace(p.Text)
		if err := requireProse("text", p.Text, MaxProseLen); err != nil {
			return nil, err
		}
		return encodePayload(p)

	case BlockDivider:
		if _, err := decodePayload[dividerPayload](raw); err != nil {
			return nil, err
		}
		return encodePayload(dividerPayload{})

	case BlockDiagram:
		p, err := decodePayload[diagramPayload](raw)
		if err != nil {
			return nil, err
		}
		p.Kind = strings.ToLower(strings.TrimSpace(p.Kind))
		if p.Kind == "" {
			p.Kind = DiagramMermaid
		}
		if p.Kind != DiagramMermaid {
			return nil, newFieldError("kind", "only \"mermaid\" is supported; raw HTML or SVG is not rendered", nil)
		}
		p.Source = strings.TrimSpace(p.Source)
		if p.Source == "" {
			return nil, newFieldError("source", "must not be empty", nil)
		}
		if len(p.Source) > MaxSourceLen {
			return nil, newFieldError("source", fmt.Sprintf("must be at most %d characters", MaxSourceLen), nil)
		}
		p.Caption = strings.TrimSpace(p.Caption)
		return encodePayload(p)

	case BlockCode:
		p, err := decodePayload[codePayload](raw)
		if err != nil {
			return nil, err
		}
		p.Content = strings.TrimRight(p.Content, "\n\t ")
		if strings.TrimSpace(p.Content) == "" {
			return nil, newFieldError("content", "must not be empty", nil)
		}
		if len(p.Content) > MaxSourceLen {
			return nil, newFieldError("content", fmt.Sprintf("must be at most %d characters", MaxSourceLen), nil)
		}
		p.Language = strings.ToLower(strings.TrimSpace(p.Language))
		if p.Language == "" {
			p.Language = "text"
		}
		p.Filename = strings.TrimSpace(p.Filename)
		if len(p.Annotations) > MaxAnnotations {
			return nil, newFieldError("annotations", fmt.Sprintf("must be at most %d entries", MaxAnnotations), nil)
		}
		for i := range p.Annotations {
			if p.Annotations[i].Line < 1 {
				return nil, newFieldError(fmt.Sprintf("annotations[%d].line", i), "must be a 1-based line number", nil)
			}
			p.Annotations[i].Note = strings.TrimSpace(p.Annotations[i].Note)
			if p.Annotations[i].Note == "" {
				return nil, newFieldError(fmt.Sprintf("annotations[%d].note", i), "must not be empty", nil)
			}
		}
		return encodePayload(p)

	case BlockDiff:
		p, err := decodePayload[diffPayload](raw)
		if err != nil {
			return nil, err
		}
		p.Filename = strings.TrimSpace(p.Filename)
		if err := requireText("filename", p.Filename); err != nil {
			return nil, err
		}
		p.Patch = strings.TrimRight(p.Patch, "\n\t ")
		if strings.TrimSpace(p.Patch) == "" {
			return nil, newFieldError("patch", "must not be empty", nil)
		}
		if len(p.Patch) > MaxSourceLen {
			return nil, newFieldError("patch", fmt.Sprintf("must be at most %d characters", MaxSourceLen), nil)
		}
		return encodePayload(p)

	case BlockDataModel:
		p, err := decodePayload[dataModelPayload](raw)
		if err != nil {
			return nil, err
		}
		p.Name = strings.TrimSpace(p.Name)
		if err := requireText("name", p.Name); err != nil {
			return nil, err
		}
		if len(p.Fields) == 0 {
			return nil, newFieldError("fields", "must describe at least one field", nil)
		}
		if len(p.Fields) > MaxFields {
			return nil, newFieldError("fields", fmt.Sprintf("must be at most %d fields", MaxFields), nil)
		}
		for i := range p.Fields {
			p.Fields[i].Name = strings.TrimSpace(p.Fields[i].Name)
			if p.Fields[i].Name == "" {
				return nil, newFieldError(fmt.Sprintf("fields[%d].name", i), "must not be empty", nil)
			}
			p.Fields[i].Type = strings.TrimSpace(p.Fields[i].Type)
			if p.Fields[i].Type == "" {
				return nil, newFieldError(fmt.Sprintf("fields[%d].type", i), "must not be empty", nil)
			}
			p.Fields[i].FK = strings.TrimSpace(p.Fields[i].FK)
			if len(p.Fields[i].FK) > MaxRefLen {
				return nil, newFieldError(fmt.Sprintf("fields[%d].fk", i),
					fmt.Sprintf("must be at most %d characters", MaxRefLen), nil)
			}
			if p.Fields[i].PK {
				p.Fields[i].Required = true
			}
			p.Fields[i].Notes = strings.TrimSpace(p.Fields[i].Notes)
		}
		if len(p.Relations) > MaxFields {
			return nil, newFieldError("relations", fmt.Sprintf("must be at most %d entries", MaxFields), nil)
		}
		for i := range p.Relations {
			p.Relations[i].From = strings.TrimSpace(p.Relations[i].From)
			p.Relations[i].To = strings.TrimSpace(p.Relations[i].To)
			if p.Relations[i].From == "" || p.Relations[i].To == "" {
				return nil, newFieldError(fmt.Sprintf("relations[%d]", i), "needs both from and to", nil)
			}
			p.Relations[i].Cardinality = strings.TrimSpace(p.Relations[i].Cardinality)
			if p.Relations[i].Cardinality == "" {
				p.Relations[i].Cardinality = "1:n"
			}
			p.Relations[i].Notes = strings.TrimSpace(p.Relations[i].Notes)
		}
		p.Notes = strings.TrimSpace(p.Notes)
		return encodePayload(p)

	case BlockFileTree:
		p, err := decodePayload[fileTreePayload](raw)
		if err != nil {
			return nil, err
		}
		p.Root = strings.TrimSpace(p.Root)
		if len(p.Entries) == 0 {
			return nil, newFieldError("entries", "must list at least one path", nil)
		}
		if len(p.Entries) > MaxTreeEntries {
			return nil, newFieldError("entries", fmt.Sprintf("must be at most %d entries", MaxTreeEntries), nil)
		}
		for i := range p.Entries {
			p.Entries[i].Path = strings.TrimSpace(p.Entries[i].Path)
			if p.Entries[i].Path == "" {
				return nil, newFieldError(fmt.Sprintf("entries[%d].path", i), "must not be empty", nil)
			}
			p.Entries[i].Kind = strings.ToLower(strings.TrimSpace(p.Entries[i].Kind))
			switch p.Entries[i].Kind {
			case "":
				p.Entries[i].Kind = "file"
			case "file", "dir":
			default:
				return nil, newFieldError(fmt.Sprintf("entries[%d].kind", i), "must be \"file\" or \"dir\"", nil)
			}
			p.Entries[i].Note = strings.TrimSpace(p.Entries[i].Note)
			p.Entries[i].Change = strings.ToLower(strings.TrimSpace(p.Entries[i].Change))
			if p.Entries[i].Change != "" && !fileChanges[p.Entries[i].Change] {
				return nil, newFieldError(fmt.Sprintf("entries[%d].change", i),
					"must be \"add\", \"modify\" or \"delete\"", nil)
			}
		}
		return encodePayload(p)

	default:
		return nil, newFieldError("type", fmt.Sprintf("unknown block type %q", string(kind)), nil)
	}
}

func decodePayload[T any](raw json.RawMessage) (T, error) {
	var out T
	if len(bytes.TrimSpace(raw)) == 0 {
		return out, newFieldError("payload", "must not be empty", nil)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, newFieldError("payload", "is not a valid object for this block type: "+err.Error(), nil)
	}
	if dec.More() {
		return out, newFieldError("payload", "must contain a single JSON object", nil)
	}
	return out, nil
}

func encodePayload[T any](p T) (json.RawMessage, error) {
	encoded, err := json.Marshal(p)
	if err != nil {
		return nil, newFieldError("payload", "cannot be encoded: "+err.Error(), nil)
	}
	return encoded, nil
}

// requireProse budgets the fields a reviewer reads as sentences. Code, diffs and schemas are
// exempt on purpose: saying more has to mean saying it in a form that can be scanned. The budget
// is a parameter because a callout and a question are read differently from a paragraph.
func requireProse(field, value string, budget int) error {
	if err := requireText(field, value); err != nil {
		return err
	}
	// Runes, not bytes: plan prose is in the reviewer's language, and an accent must not cost double.
	if n := utf8.RuneCountInString(value); n > budget {
		return newFieldError(field, fmt.Sprintf(
			"must be at most %d characters and this is %d; move the detail into a diagram, data_model, api_contract, code or diff block, which are not capped",
			budget, n), nil)
	}
	return nil
}

func requireText(field, value string) error {
	if value == "" {
		return newFieldError(field, "must not be empty", nil)
	}
	if len(value) > MaxTextLen {
		return newFieldError(field, fmt.Sprintf("must be at most %d characters", MaxTextLen), nil)
	}
	return nil
}

func trimList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
