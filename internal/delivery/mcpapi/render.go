package mcpapi

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jorgelhd94/lightmap/internal/domain/plan"
	"github.com/jorgelhd94/lightmap/internal/domain/source"
)

func renderPlan(p *plan.Plan, src *source.Source, comments []plan.Comment, names map[string]string, url string, now time.Time) string {
	var b strings.Builder

	fmt.Fprintf(&b, "plan %s %q [%s]\n", p.ID, p.Title, p.Status)
	fmt.Fprintf(&b, "source: %s\n", renderSourceLine(src))
	fmt.Fprintf(&b, "url: %s\n", url)
	if p.Language != "" && p.Language != plan.DefaultLanguage {
		fmt.Fprintf(&b, "language: %s\n", p.Language)
	}
	if p.Summary != "" {
		fmt.Fprintf(&b, "summary: %s\n", p.Summary)
	}
	if p.IsArchived() {
		fmt.Fprintf(&b, "archived: %s — a human took this plan out of circulation; do not act on it\n",
			humanizeSince(*p.ArchivedAt, now))
	}
	if p.DecidedBy != "" && p.DecidedAt != nil {
		fmt.Fprintf(&b, "decided: %s by %s (%s)\n", p.Status, displayName(names, p.DecidedBy), humanizeSince(*p.DecidedAt, now))
	}

	// One flat listing, in document order. The [block-id] prefix is what update_plan_blocks and
	// comment anchors address, so it stays.
	fmt.Fprintf(&b, "\nblocks (%d):\n", len(p.Blocks))
	for _, block := range p.Blocks {
		fmt.Fprintf(&b, "  %s\n", renderBlock(block))
	}

	unresolved := unresolvedOnly(comments)
	fmt.Fprintf(&b, "\nfeedback: %d unresolved of %d\n", len(unresolved), len(comments))
	if len(unresolved) > 0 {
		b.WriteString("read it with get_plan_feedback\n")
	}
	b.WriteString(nextStepHint(p.Status))
	return b.String()
}

func renderBlock(b plan.Block) string {
	fields := decodePayload(b.Payload)

	switch b.Type {
	case plan.BlockHeading:
		return fmt.Sprintf("[%s] h%s: %s", b.ID, text(fields["level"]), text(fields["text"]))
	case plan.BlockOpenQuestion:
		answer := text(fields["answer"])
		if answer != "" {
			return fmt.Sprintf("[%s] open_question: %s -> %s", b.ID, text(fields["q"]), answer)
		}
		return fmt.Sprintf("[%s] open_question: %s", b.ID, text(fields["q"]))
	case plan.BlockFlowRef:
		return fmt.Sprintf("[%s] flow_ref: %s depth=%s", b.ID, text(fields["entry"]), text(fields["depth"]))
	case plan.BlockAPIContract:
		contract := fmt.Sprintf("[%s] api_contract: %s %s", b.ID, text(fields["method"]), text(fields["route"]))
		if status := text(fields["status"]); status != "" {
			contract += " -> " + status
		}
		return contract
	case plan.BlockFileMap:
		return fmt.Sprintf("[%s] file_map: %s", b.ID, renderFileMap(fields))
	case plan.BlockRisk:
		return fmt.Sprintf("[%s] risk(%s): %s", b.ID, text(fields["level"]), text(fields["text"]))
	case plan.BlockCallout:
		return fmt.Sprintf("[%s] callout(%s): %s", b.ID, text(fields["tone"]),
			summarize(text(fields["title"]), text(fields["text"])))
	case plan.BlockNote:
		return fmt.Sprintf("[%s] note: %s", b.ID, text(fields["text"]))
	case plan.BlockQuote:
		return fmt.Sprintf("[%s] quote: %s", b.ID, text(fields["text"]))
	case plan.BlockListItem:
		return fmt.Sprintf("[%s] list_item(%s%s): %s", b.ID, text(fields["marker"]),
			listItemState(fields), text(fields["text"]))
	case plan.BlockDivider:
		return fmt.Sprintf("[%s] divider", b.ID)
	case plan.BlockDiagram:
		return fmt.Sprintf("[%s] diagram(%s): %s", b.ID, text(fields["kind"]), summarize(text(fields["caption"]), text(fields["source"])))
	case plan.BlockCode:
		return fmt.Sprintf("[%s] code(%s): %s %d line(s)", b.ID, text(fields["language"]),
			orPlaceholder(text(fields["filename"]), "inline"), countLines(text(fields["content"])))
	case plan.BlockDiff:
		return fmt.Sprintf("[%s] diff: %s %s", b.ID, text(fields["filename"]), diffStat(text(fields["patch"])))
	case plan.BlockDataModel:
		return fmt.Sprintf("[%s] data_model: %s (%s)", b.ID, text(fields["name"]), renderFieldList(fields["fields"]))
	case plan.BlockFileTree:
		return fmt.Sprintf("[%s] file_tree: %s", b.ID, renderTree(fields))
	default:
		return fmt.Sprintf("[%s] %s: %s", b.ID, b.Type, string(b.Payload))
	}
}

func listItemState(fields map[string]any) string {
	state := ""
	if checked, _ := fields["checked"].(bool); checked {
		state = " done"
	}
	if indent := text(fields["indent"]); indent != "" && indent != "0" {
		state += " indent=" + indent
	}
	return state
}

func renderFileMap(fields map[string]any) string {
	var parts []string
	for _, group := range []string{"create", "modify", "delete"} {
		values, ok := fields[group].([]any)
		if !ok || len(values) == 0 {
			continue
		}
		names := make([]string, 0, len(values))
		for _, v := range values {
			names = append(names, text(v))
		}
		parts = append(parts, fmt.Sprintf("%s %s", group, strings.Join(names, " ")))
	}
	if len(parts) == 0 {
		return "(empty)"
	}
	return strings.Join(parts, "; ")
}

func summarize(preferred, fallback string) string {
	value := preferred
	if value == "" {
		value = strings.ReplaceAll(fallback, "\n", " ")
	}
	const limit = 90
	if len(value) > limit {
		return value[:limit] + "…"
	}
	return value
}

func orPlaceholder(value, placeholder string) string {
	if value == "" {
		return placeholder
	}
	return value
}

func countLines(value string) int {
	if value == "" {
		return 0
	}
	return strings.Count(value, "\n") + 1
}

func diffStat(patch string) string {
	var added, removed int
	for _, line := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
		case strings.HasPrefix(line, "+"):
			added++
		case strings.HasPrefix(line, "-"):
			removed++
		}
	}
	return fmt.Sprintf("+%d/-%d", added, removed)
}

func renderFieldList(value any) string {
	fields, ok := value.([]any)
	if !ok || len(fields) == 0 {
		return "no fields"
	}
	names := make([]string, 0, len(fields))
	for _, entry := range fields {
		field, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		names = append(names, fmt.Sprintf("%s %s", text(field["name"]), text(field["type"])))
	}
	return strings.Join(names, ", ")
}

func renderTree(fields map[string]any) string {
	entries, ok := fields["entries"].([]any)
	if !ok || len(entries) == 0 {
		return "(empty)"
	}
	root := text(fields["root"])
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		item, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		path := text(item["path"])
		if root != "" {
			path = root + "/" + path
		}
		paths = append(paths, path)
	}
	return strings.Join(paths, " ")
}

func displayName(names map[string]string, id string) string {
	if name, ok := names[id]; ok && name != "" {
		return name
	}
	return id
}

func renderFeedback(p *plan.Plan, comments []plan.Comment, names map[string]string, url string) string {
	if len(comments) == 0 {
		return fmt.Sprintf("plan %s [%s]: no unresolved feedback.\n%s", p.ID, p.Status, nextStepHint(p.Status))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "plan %s [%s]: %d unresolved comment(s)\n", p.ID, p.Status, len(comments))
	fmt.Fprintf(&b, "url: %s\n\n", url)

	byAnchor := map[string][]plan.Comment{}
	var anchors []string
	for _, c := range comments {
		if _, seen := byAnchor[c.Anchor()]; !seen {
			anchors = append(anchors, c.Anchor())
		}
		byAnchor[c.Anchor()] = append(byAnchor[c.Anchor()], c)
	}
	sort.Strings(anchors)

	for _, anchor := range anchors {
		fmt.Fprintf(&b, "%s%s\n", anchor, locate(p, byAnchor[anchor][0].BlockID))
		for _, c := range byAnchor[anchor] {
			fmt.Fprintf(&b, "  %s by %s: %s\n", c.ID, displayName(names, c.AuthorID), c.Body)
		}
	}
	b.WriteString("\nfix the plan with update_plan_blocks, then close each comment with resolve_comment(comment_id, reply).\n")
	return b.String()
}

// A bare block id makes the agent re-read the plan to find out what was criticised, so the
// anchor carries the block's kind and the section it sits under.
func locate(p *plan.Plan, blockID string) string {
	block, ok := p.Block(blockID)
	if !ok {
		return ""
	}
	section, found := p.SectionOf(blockID)
	if !found || section.Title() == "" {
		return fmt.Sprintf("  (%s)", block.Type)
	}
	return fmt.Sprintf("  (%s, under %q)", block.Type, section.Title())
}

func renderPlanList(summaries []planListItem) string {
	if len(summaries) == 0 {
		return "no plans matched."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d plan(s):\n", len(summaries))
	for _, s := range summaries {
		fmt.Fprintf(&b, "  %s [%s] %q — %d blocks, %d open question(s), %d unresolved comment(s)\n",
			s.ID, s.Status, s.Title, s.Blocks, s.OpenQuestions, s.Unresolved)
	}
	return b.String()
}

type planListItem struct {
	ID            string
	Status        string
	Title         string
	Blocks        int
	OpenQuestions int
	Unresolved    int
}

func renderSourceLine(src *source.Source) string {
	if src == nil {
		return "unknown"
	}
	if src.LastIndexedAt == nil {
		return fmt.Sprintf("%s (%s, code map not indexed yet)", src.Name, src.Kind)
	}
	return fmt.Sprintf("%s (%s, indexed %s)", src.Name, src.Kind, src.LastIndexedAt.Format(time.RFC3339))
}

func nextStepHint(status plan.Status) string {
	switch status {
	case plan.StatusDraft:
		return "next: publish_plan to send it for review.\n"
	case plan.StatusInReview:
		return "next: wait for the reviewer; poll get_plan_status.\n"
	case plan.StatusChangesRequested:
		return "next: get_plan_feedback, apply update_plan_blocks, resolve_comment, then publish_plan again.\n"
	case plan.StatusApproved:
		return "next: implementation is unlocked; the plan is now frozen.\n"
	case plan.StatusDone:
		return "next: nothing, the plan is done.\n"
	case plan.StatusRejected:
		return "next: nothing, the plan was rejected.\n"
	default:
		return ""
	}
}

func unresolvedOnly(comments []plan.Comment) []plan.Comment {
	var out []plan.Comment
	for _, c := range comments {
		if !c.Resolved {
			out = append(out, c)
		}
	}
	return out
}

func decodePayload(raw json.RawMessage) map[string]any {
	fields := map[string]any{}
	_ = json.Unmarshal(raw, &fields)
	return fields
}

func text(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%g", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func humanizeSince(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%d d ago", int(d.Hours()/24))
	}
}
