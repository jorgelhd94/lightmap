package plan

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Markdown renders the plan as a document. It is the canonical text form: what the reviewer
// copies out, and what the editor will parse back, so every block carries an anchor comment
// with its id. Anchors are HTML comments because no renderer shows them and no parser trips
// on them.
func (p *Plan) Markdown(sourceName string) string {
	var b strings.Builder

	b.WriteString("---\n")
	b.WriteString("lightmap: plan\n")
	fmt.Fprintf(&b, "id: %s\n", p.ID)
	if sourceName != "" {
		fmt.Fprintf(&b, "source: %s\n", sourceName)
	}
	fmt.Fprintf(&b, "status: %s\n", p.Status)
	fmt.Fprintf(&b, "language: %s\n", languageOr(p.Language))
	b.WriteString("---\n\n")

	fmt.Fprintf(&b, "# %s\n\n", p.Title)
	if p.Summary != "" {
		fmt.Fprintf(&b, "%s\n\n", p.Summary)
	}

	for _, block := range p.Blocks {
		writeBlock(&b, block)
	}

	// One trailing newline, the way a file ends.
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func writeBlock(b *strings.Builder, block Block) {
	fmt.Fprintf(b, "<!-- lightmap block=%s type=%s -->\n", block.ID, block.Type)
	fmt.Fprintf(b, "%s\n\n", renderBlockMarkdown(block))
}

func renderBlockMarkdown(block Block) string {
	switch block.Type {
	case BlockNote:
		return payloadOf[notePayload](block).Text

	case BlockHeading:
		p := payloadOf[headingPayload](block)
		return strings.Repeat("#", p.Level) + " " + p.Text

	case BlockQuote:
		return strings.Join(quote(payloadOf[quotePayload](block).Text), "\n")

	case BlockListItem:
		p := payloadOf[listItemPayload](block)
		// Every ordered item renders "1.": the number a reader sees comes from its place in the
		// run, and storing one would let it disagree with the run it sits in.
		bullet := map[string]string{"bullet": "-", "ordered": "1.", "todo": "- [ ]"}[p.Marker]
		if p.Marker == "todo" && p.Checked {
			bullet = "- [x]"
		}
		return strings.Repeat("  ", p.Indent) + bullet + " " + p.Text

	case BlockDivider:
		return "---"

	case BlockRisk:
		p := payloadOf[riskPayload](block)
		return alert(riskAlerts[p.Level], fmt.Sprintf("**Risk: %s**", p.Level), p.Text)

	case BlockCallout:
		p := payloadOf[calloutPayload](block)
		title := ""
		if p.Title != "" {
			title = "**" + p.Title + "**"
		}
		return alert(calloutAlerts[p.Tone], title, p.Text)

	case BlockOpenQuestion:
		return renderQuestion(payloadOf[openQuestionPayload](block))

	case BlockDiagram:
		p := payloadOf[diagramPayload](block)
		out := fence("mermaid", p.Source)
		if p.Caption != "" {
			out += "\n_" + p.Caption + "_"
		}
		return out

	case BlockCode:
		p := payloadOf[codePayload](block)
		var lines []string
		if p.Filename != "" {
			lines = append(lines, "`"+p.Filename+"`")
		}
		lines = append(lines, fence(p.Language, p.Content))
		for _, a := range p.Annotations {
			lines = append(lines, fmt.Sprintf("- line %d: %s", a.Line, a.Note))
		}
		return strings.Join(lines, "\n")

	case BlockDiff:
		p := payloadOf[diffPayload](block)
		return "`" + p.Filename + "`\n" + fence("diff", p.Patch)

	case BlockDataModel:
		return renderDataModel(payloadOf[dataModelPayload](block))

	case BlockAPIContract:
		return renderContract(payloadOf[apiContractPayload](block))

	case BlockFileMap:
		p := payloadOf[fileMapPayload](block)
		var lines []string
		for _, group := range []struct {
			verb  string
			paths []string
		}{{"create", p.Create}, {"modify", p.Modify}, {"delete", p.Delete}} {
			for _, path := range group.paths {
				lines = append(lines, fmt.Sprintf("- %s `%s`", group.verb, path))
			}
		}
		return strings.Join(lines, "\n")

	case BlockFileTree:
		return renderFileTree(payloadOf[fileTreePayload](block))

	case BlockFlowRef:
		p := payloadOf[flowRefPayload](block)
		depth := DefaultFlowDepth
		if p.Depth != nil {
			depth = *p.Depth
		}
		return fmt.Sprintf("Flow from `%s`, depth %d", p.Entry, depth)
	}
	return ""
}

// What happens to a file, in the two characters a tree can carry without a column of its own.
var changeMarks = map[string]string{"add": "A ", "modify": "M ", "delete": "D "}

var riskAlerts = map[Risk]string{RiskLow: "NOTE", RiskMedium: "WARNING", RiskHigh: "CAUTION"}

var calloutAlerts = map[string]string{
	"info": "NOTE", "decision": "IMPORTANT", "warning": "WARNING", "danger": "CAUTION", "success": "TIP",
}

// alert uses GitHub's blockquote alert syntax, which Obsidian and most viewers also render.
func alert(kind, title, body string) string {
	if kind == "" {
		kind = "NOTE"
	}
	lines := []string{"> [!" + kind + "]"}
	if title != "" {
		lines = append(lines, "> "+title)
	}
	lines = append(lines, quote(body)...)
	return strings.Join(lines, "\n")
}

func quote(text string) []string {
	var out []string
	for line := range strings.SplitSeq(text, "\n") {
		out = append(out, strings.TrimRight("> "+line, " "))
	}
	return out
}

func renderQuestion(p openQuestionPayload) string {
	lines := []string{"> [!IMPORTANT]", "> **" + p.Question + "**"}
	for _, option := range p.Options {
		if option == p.Recommended {
			lines = append(lines, "> - "+option+" _(recommended)_")
			continue
		}
		lines = append(lines, "> - "+option)
	}
	if p.Answer != "" {
		lines = append(lines, ">", "> **Answer:** "+p.Answer)
	}
	return strings.Join(lines, "\n")
}

func renderDataModel(p dataModelPayload) string {
	lines := []string{"**" + p.Name + "**", "",
		"| Field | Type | Required | Key | Notes |",
		"| --- | --- | --- | --- | --- |"}
	for _, f := range p.Fields {
		key := ""
		switch {
		case f.PK:
			key = "pk"
		case f.FK != "":
			key = "fk → " + f.FK
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s |",
			f.Name, f.Type, yesNo(f.Required), key, cell(f.Notes)))
	}
	if len(p.Relations) > 0 {
		lines = append(lines, "", "| From | To | Cardinality | Notes |", "| --- | --- | --- | --- |")
		for _, r := range p.Relations {
			lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s |", r.From, r.To, r.Cardinality, cell(r.Notes)))
		}
	}
	if p.Notes != "" {
		lines = append(lines, "", p.Notes)
	}
	return strings.Join(lines, "\n")
}

func renderContract(p apiContractPayload) string {
	head := fmt.Sprintf("**%s** `%s`", p.Method, p.Route)
	if p.Status != "" {
		head += " → " + p.Status
	}
	if p.Auth {
		head += " · auth required"
	}
	lines := []string{head}
	if p.Summary != "" {
		lines = append(lines, "", p.Summary)
	}
	if len(p.Parameters) > 0 {
		lines = append(lines, "", "| Parameter | In | Type | Required | Description |", "| --- | --- | --- | --- | --- |")
		for _, param := range p.Parameters {
			lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s |",
				param.Name, param.In, cell(param.Type), yesNo(param.Required), cell(param.Description)))
		}
	}
	if len(p.Responses) > 0 {
		lines = append(lines, "", "| Status | Description |", "| --- | --- |")
		for _, response := range p.Responses {
			lines = append(lines, fmt.Sprintf("| %s | %s |", response.Status, cell(response.Description)))
		}
		for _, response := range p.Responses {
			if response.Example != "" {
				lines = append(lines, "", fmt.Sprintf("Example response %s:", response.Status), fence("json", response.Example))
			}
		}
	}
	if p.Request != "" {
		lines = append(lines, "", "Request:", fence("json", p.Request))
	}
	if p.Response != "" {
		lines = append(lines, "", "Response:", fence("json", p.Response))
	}
	return strings.Join(lines, "\n")
}

func renderFileTree(p fileTreePayload) string {
	var lines []string
	indent := ""
	if p.Root != "" {
		lines = append(lines, p.Root+"/")
		indent = "  "
	}

	marked := make([]string, len(p.Entries))
	width := 0
	for i, entry := range p.Entries {
		marked[i] = changeMarks[entry.Change] + entry.Path
		if entry.Kind == "dir" {
			marked[i] += "/"
		}
		if entry.Note != "" && len(marked[i]) > width {
			width = len(marked[i])
		}
	}
	for i, entry := range p.Entries {
		if entry.Note == "" {
			lines = append(lines, indent+marked[i])
			continue
		}
		lines = append(lines, fmt.Sprintf("%s%-*s # %s", indent, width+1, marked[i], entry.Note))
	}
	return fence("text", strings.Join(lines, "\n"))
}

// fence grows past three backticks when the content holds a fence of its own.
func fence(language, content string) string {
	ticks := "```"
	for strings.Contains(content, ticks) {
		ticks += "`"
	}
	return ticks + language + "\n" + content + "\n" + ticks
}

func payloadOf[T any](block Block) T {
	var out T
	_ = json.Unmarshal(block.Payload, &out)
	return out
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

// cell keeps a pipe inside a value from splitting the markdown table column.
func cell(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "|", "\\|"), "\n", " ")
}

func languageOr(language string) string {
	if language == "" {
		return DefaultLanguage
	}
	return language
}
