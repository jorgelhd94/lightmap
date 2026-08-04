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

	// Author order, not derived groups: a heading a reviewer wrote is a block like any other.
	for _, block := range p.Blocks {
		if block.StepID == "" {
			writeBlock(&b, block)
		}
	}

	for i, step := range p.Steps {
		// The visible meta line below is for reading; dependencies live here so an edit to the
		// prose cannot silently rewire the graph.
		fmt.Fprintf(&b, "<!-- lightmap step=%s", step.ID)
		if len(step.ParentIDs) > 0 {
			fmt.Fprintf(&b, " after=%s", strings.Join(step.ParentIDs, ","))
		}
		b.WriteString(" -->\n")
		fmt.Fprintf(&b, "### %d. %s\n\n", i+1, step.Title)
		if meta := stepMeta(p, step); meta != "" {
			fmt.Fprintf(&b, "%s\n\n", meta)
		}
		if step.Rationale != "" {
			fmt.Fprintf(&b, "%s\n\n", step.Rationale)
		}
		for _, block := range p.BlocksForStep(step.ID) {
			writeBlock(&b, block)
		}
	}

	// One trailing newline, the way a file ends.
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func writeBlock(b *strings.Builder, block Block) {
	fmt.Fprintf(b, "<!-- lightmap block=%s type=%s -->\n", block.ID, block.Type)
	fmt.Fprintf(b, "%s\n\n", renderBlockMarkdown(block))
}

// stepMeta puts risk, order and touched files on one scannable line, in English: it is chrome
// around the plan, not the reviewer's prose.
func stepMeta(p *Plan, step Step) string {
	parts := []string{fmt.Sprintf("`risk: %s`", step.Risk)}

	if len(step.ParentIDs) > 0 {
		var numbers []string
		for _, parent := range step.ParentIDs {
			for i, candidate := range p.Steps {
				if candidate.ID == parent {
					numbers = append(numbers, fmt.Sprintf("%d", i+1))
				}
			}
		}
		if len(numbers) > 0 {
			parts = append(parts, "after step "+strings.Join(numbers, ", "))
		}
	}
	if len(step.Refs) > 0 {
		quoted := make([]string, len(step.Refs))
		for i, ref := range step.Refs {
			quoted[i] = "`" + ref + "`"
		}
		parts = append(parts, "touches "+strings.Join(quoted, ", "))
	}
	return strings.Join(parts, " · ")
}

func renderBlockMarkdown(block Block) string {
	switch block.Type {
	case BlockNote:
		return payloadOf[notePayload](block).Text

	case BlockHeading:
		p := payloadOf[headingPayload](block)
		return strings.Repeat("#", p.Level) + " " + p.Text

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

	width := 0
	for _, entry := range p.Entries {
		if entry.Note != "" && len(entry.Path) > width {
			width = len(entry.Path)
		}
	}
	for _, entry := range p.Entries {
		path := entry.Path
		if entry.Kind == "dir" {
			path += "/"
		}
		if entry.Note == "" {
			lines = append(lines, indent+path)
			continue
		}
		lines = append(lines, fmt.Sprintf("%s%-*s # %s", indent, width+1, path, entry.Note))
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
