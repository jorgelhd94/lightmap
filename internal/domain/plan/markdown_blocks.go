package plan

import (
	"encoding/json"
	"strconv"
	"strings"
)

// parseBlockMarkdown is the inverse of renderBlockMarkdown, one type at a time. The block's
// type comes from its anchor, so nothing here has to guess what it is reading.
func parseBlockMarkdown(kind BlockType, body string) (json.RawMessage, error) {
	switch kind {
	case BlockNote:
		return encodePayload(notePayload{Text: body})

	case BlockHeading:
		text := strings.TrimSpace(body)
		hashes := 0
		for strings.HasPrefix(text, "#") {
			text = text[1:]
			hashes++
		}
		// "## " is the document's top level, and it clamps rather than rejecting: a heading a
		// reviewer nested too deep is still a heading, and losing it would be worse.
		level := min(max(hashes, 2), 4)
		return encodePayload(headingPayload{Level: level, Text: strings.TrimSpace(text)})

	case BlockQuote:
		return encodePayload(quotePayload{Text: strings.TrimSpace(strings.Join(unquote(body), "\n"))})

	case BlockListItem:
		return encodePayload(parseListItem(body))

	case BlockDivider:
		return encodePayload(dividerPayload{})

	case BlockRisk:
		title, text := splitAlert(body)
		return encodePayload(riskPayload{
			Level: Risk(strings.TrimSpace(strings.TrimPrefix(unbold(title), "Risk:"))),
			Text:  text,
		})

	case BlockCallout:
		title, text := splitAlert(body)
		return encodePayload(calloutPayload{
			Tone:  toneOfAlert(body),
			Title: unbold(title),
			Text:  text,
		})

	case BlockOpenQuestion:
		return parseQuestion(body)

	case BlockDiagram:
		source, after := takeFence(body)
		return encodePayload(diagramPayload{
			Kind:    DiagramMermaid,
			Source:  source,
			Caption: strings.Trim(strings.TrimSpace(after), "_"),
		})

	case BlockCode:
		return parseCode(body)

	case BlockDiff:
		filename, rest, _ := strings.Cut(body, "\n")
		patch, _ := takeFence(rest)
		return encodePayload(diffPayload{Filename: strings.Trim(strings.TrimSpace(filename), "`"), Patch: patch})

	case BlockDataModel:
		return parseDataModel(body)

	case BlockAPIContract:
		return parseContract(body)

	case BlockFileMap:
		return parseFileMap(body)

	case BlockFileTree:
		return parseFileTree(body)

	case BlockFlowRef:
		return parseFlowRef(body)
	}
	return nil, newFieldError("type", "unknown block type "+string(kind), nil)
}

// splitAlert peels the "> [!NOTE]" line and an optional bold title off a blockquote alert.
func splitAlert(body string) (title, text string) {
	lines := unquote(body)
	if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[0]), "[!") {
		lines = lines[1:]
	}
	if len(lines) > 0 && strings.HasPrefix(lines[0], "**") && strings.HasSuffix(strings.TrimSpace(lines[0]), "**") {
		title = strings.TrimSpace(lines[0])
		lines = lines[1:]
	}
	return title, strings.TrimSpace(strings.Join(lines, "\n"))
}

func toneOfAlert(body string) string {
	kind := ""
	if start := strings.Index(body, "[!"); start >= 0 {
		if end := strings.Index(body[start:], "]"); end > 0 {
			kind = body[start+2 : start+end]
		}
	}
	for tone, alert := range calloutAlerts {
		if alert == kind {
			return tone
		}
	}
	return "info"
}

func unquote(body string) []string {
	var out []string
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == ">" {
			out = append(out, "")
			continue
		}
		out = append(out, strings.TrimPrefix(trimmed, "> "))
	}
	return out
}

func unbold(value string) string {
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(value), "**"), "**"))
}

// parseListItem reads back what renderBlockMarkdown wrote: two spaces of indent per level, then
// the marker. An ordered item accepts any number, since the one rendered is only ever "1.".
func parseListItem(body string) listItemPayload {
	line := strings.TrimRight(strings.SplitN(body, "\n", 2)[0], " ")
	indent := (len(line) - len(strings.TrimLeft(line, " "))) / 2
	line = strings.TrimLeft(line, " ")

	p := listItemPayload{Marker: "bullet", Indent: min(indent, MaxListIndent)}
	switch {
	case strings.HasPrefix(line, "- [x] "), strings.HasPrefix(line, "- [X] "):
		p.Marker, p.Checked, line = "todo", true, line[6:]
	case strings.HasPrefix(line, "- [ ] "):
		p.Marker, line = "todo", line[6:]
	case strings.HasPrefix(line, "- "):
		line = line[2:]
	default:
		if number, rest, found := strings.Cut(line, ". "); found && isDigits(number) {
			p.Marker, line = "ordered", rest
		}
	}
	p.Text = strings.TrimSpace(line)
	return p
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	return strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

func parseQuestion(body string) (json.RawMessage, error) {
	lines := unquote(body)
	p := openQuestionPayload{}

	for i, line := range lines {
		switch {
		case i == 0 && strings.HasPrefix(line, "[!"):
		case p.Question == "" && strings.HasPrefix(line, "**") && !strings.HasPrefix(line, "**Answer:"):
			p.Question = unbold(line)
		case strings.HasPrefix(line, "- "):
			option := strings.TrimPrefix(line, "- ")
			if trimmed, found := strings.CutSuffix(option, " _(recommended)_"); found {
				option = trimmed
				p.Recommended = option
			}
			p.Options = append(p.Options, option)
		case strings.HasPrefix(line, "**Answer:**"):
			p.Answer = strings.TrimSpace(strings.TrimPrefix(line, "**Answer:**"))
		}
	}
	return encodePayload(p)
}

func parseCode(body string) (json.RawMessage, error) {
	lines := strings.Split(body, "\n")
	p := codePayload{}

	at := 0
	if at < len(lines) && leadingTicks(strings.TrimSpace(lines[at])) == "" {
		p.Filename = strings.Trim(strings.TrimSpace(lines[at]), "`")
		at++
	}
	p.Language = fenceLanguage(strings.Join(lines[at:], "\n"))
	content, after := takeFence(strings.Join(lines[at:], "\n"))
	p.Content = content

	for _, line := range strings.Split(after, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "- line ") {
			continue
		}
		number, note, ok := strings.Cut(strings.TrimPrefix(trimmed, "- line "), ": ")
		if !ok {
			continue
		}
		parsed, err := strconv.Atoi(strings.TrimSpace(number))
		if err != nil {
			continue
		}
		p.Annotations = append(p.Annotations, codeAnnotation{Line: parsed, Note: strings.TrimSpace(note)})
	}
	return encodePayload(p)
}

func parseDataModel(body string) (json.RawMessage, error) {
	p := dataModelPayload{}
	var notes []string

	for _, chunk := range splitBlank(body) {
		switch {
		case strings.HasPrefix(chunk, "**") && p.Name == "":
			p.Name = unbold(chunk)
		case strings.HasPrefix(chunk, "| Field |"):
			for _, row := range tableRows(chunk) {
				field := dataModelField{Name: row[0], Type: at(row, 1), Notes: at(row, 4)}
				field.Required = at(row, 2) == "yes"
				switch key := at(row, 3); {
				case key == "pk":
					field.PK = true
				case strings.HasPrefix(key, "fk → "):
					field.FK = strings.TrimPrefix(key, "fk → ")
				}
				p.Fields = append(p.Fields, field)
			}
		case strings.HasPrefix(chunk, "| From |"):
			for _, row := range tableRows(chunk) {
				p.Relations = append(p.Relations, dataRelation{
					From: row[0], To: at(row, 1), Cardinality: at(row, 2), Notes: at(row, 3),
				})
			}
		default:
			notes = append(notes, chunk)
		}
	}
	p.Notes = strings.Join(notes, "\n\n")
	return encodePayload(p)
}

func parseContract(body string) (json.RawMessage, error) {
	p := apiContractPayload{}
	var summary []string
	label := ""

	for _, chunk := range splitBlank(body) {
		switch {
		case strings.HasPrefix(chunk, "**") && p.Method == "":
			parseContractHead(&p, chunk)
		case strings.HasPrefix(chunk, "| Parameter |"):
			for _, row := range tableRows(chunk) {
				p.Parameters = append(p.Parameters, apiParameter{
					Name: row[0], In: at(row, 1), Type: at(row, 2),
					Required: at(row, 3) == "yes", Description: at(row, 4),
				})
			}
		case strings.HasPrefix(chunk, "| Status |"):
			for _, row := range tableRows(chunk) {
				p.Responses = append(p.Responses, apiResponse{Status: row[0], Description: at(row, 1)})
			}
		case chunk == "Request:" || chunk == "Response:" || strings.HasPrefix(chunk, "Example response "):
			label = chunk
		case leadingTicks(chunk) != "":
			content, _ := takeFence(chunk)
			switch {
			case label == "Request:":
				p.Request = content
			case label == "Response:":
				p.Response = content
			case strings.HasPrefix(label, "Example response "):
				status := strings.TrimSuffix(strings.TrimPrefix(label, "Example response "), ":")
				for i := range p.Responses {
					if p.Responses[i].Status == status {
						p.Responses[i].Example = content
					}
				}
			}
			label = ""
		default:
			summary = append(summary, chunk)
		}
	}
	p.Summary = strings.Join(summary, "\n\n")
	return encodePayload(p)
}

func parseContractHead(p *apiContractPayload, head string) {
	if strings.HasSuffix(head, " · auth required") {
		p.Auth = true
		head = strings.TrimSuffix(head, " · auth required")
	}
	if route, status, ok := strings.Cut(head, " → "); ok {
		p.Status = strings.TrimSpace(status)
		head = route
	}
	method, route, _ := strings.Cut(head, "** ")
	p.Method = strings.TrimPrefix(strings.TrimSpace(method), "**")
	p.Route = strings.Trim(strings.TrimSpace(route), "`")
}

func parseFileMap(body string) (json.RawMessage, error) {
	p := fileMapPayload{}
	for _, line := range strings.Split(body, "\n") {
		verb, path, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "- "), " ")
		if !ok {
			continue
		}
		path = strings.Trim(strings.TrimSpace(path), "`")
		switch verb {
		case "create":
			p.Create = append(p.Create, path)
		case "modify":
			p.Modify = append(p.Modify, path)
		case "delete":
			p.Delete = append(p.Delete, path)
		}
	}
	return encodePayload(p)
}

func parseFileTree(body string) (json.RawMessage, error) {
	content, _ := takeFence(body)
	p := fileTreePayload{}

	for i, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if i == 0 && !strings.HasPrefix(line, " ") && strings.HasSuffix(line, "/") {
			p.Root = strings.TrimSuffix(line, "/")
			continue
		}
		path, note, _ := strings.Cut(strings.TrimSpace(line), " # ")
		entry := fileTreeEntry{Path: strings.TrimSpace(path), Note: strings.TrimSpace(note), Kind: "file"}
		for change, mark := range changeMarks {
			if trimmed, found := strings.CutPrefix(entry.Path, mark); found {
				entry.Path, entry.Change = trimmed, change
				break
			}
		}
		if trimmed, found := strings.CutSuffix(entry.Path, "/"); found {
			entry.Path, entry.Kind = trimmed, "dir"
		}
		p.Entries = append(p.Entries, entry)
	}
	return encodePayload(p)
}

func parseFlowRef(body string) (json.RawMessage, error) {
	entry, depth, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(body), "Flow from "), ", depth ")
	p := flowRefPayload{Entry: strings.Trim(strings.TrimSpace(entry), "`")}
	if parsed, err := strconv.Atoi(strings.TrimSpace(depth)); err == nil {
		p.Depth = &parsed
	}
	return encodePayload(p)
}

// takeFence returns the content of the first fenced run and whatever follows it.
func takeFence(body string) (content, after string) {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		ticks := leadingTicks(strings.TrimSpace(line))
		if ticks == "" {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == ticks {
				return strings.Join(lines[i+1:j], "\n"), strings.Join(lines[j+1:], "\n")
			}
		}
		return strings.Join(lines[i+1:], "\n"), ""
	}
	return strings.TrimSpace(body), ""
}

func fenceLanguage(body string) string {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if ticks := leadingTicks(trimmed); ticks != "" {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, ticks))
		}
	}
	return ""
}

// splitBlank cuts a block body into paragraphs, keeping fenced content whole.
func splitBlank(body string) []string {
	var out []string
	var current []string
	fence := ""

	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence == "" {
			if ticks := leadingTicks(trimmed); ticks != "" {
				fence = ticks
			} else if trimmed == "" {
				if len(current) > 0 {
					out = append(out, strings.Join(current, "\n"))
					current = nil
				}
				continue
			}
		} else if trimmed == fence {
			fence = ""
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		out = append(out, strings.Join(current, "\n"))
	}
	return out
}

// tableRows drops the header and separator and splits each remaining row into its cells.
func tableRows(table string) [][]string {
	var out [][]string
	for i, line := range strings.Split(table, "\n") {
		trimmed := strings.TrimSpace(line)
		if i < 2 || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(trimmed, "|"), "|")
		row := make([]string, len(cells))
		for j, value := range cells {
			row[j] = strings.ReplaceAll(strings.TrimSpace(value), "\\|", "|")
		}
		if len(row) > 0 && row[0] != "" {
			out = append(out, row)
		}
	}
	return out
}

func at(row []string, i int) string {
	if i < len(row) {
		return row[i]
	}
	return ""
}
