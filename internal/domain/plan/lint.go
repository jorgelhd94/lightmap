package plan

import (
	"fmt"
	"regexp"
	"strings"
)

// A plan that trips one of these is still valid and still saved. The budgets in blocks.go refuse
// what the domain will not carry; this only reports what a reviewer will struggle to read, because
// rejecting a plan over style would cost more attention than the style does.
const (
	// Comprehension falls off a cliff past this: readers take under half of a 30-word sentence.
	MaxReadableSentence = 30
	// If everything is red, nothing is. The queue already surfaces only the loudest one.
	MaxDangerCallouts = 2
	// Prose with no structure between it is what makes a reviewer skim instead of read.
	MaxProseRun = 3
)

// Warning is advice the agent can act on, not an error. It names the block so a fix is one call.
type Warning struct {
	BlockID string
	Rule    string
	Message string
}

func (w Warning) String() string {
	if w.BlockID == "" {
		return w.Message
	}
	return fmt.Sprintf("[%s] %s", w.BlockID, w.Message)
}

// Lint reports what would make the plan hard to review. It is advisory everywhere: the MCP tools
// return it beside the plan they just wrote, so the agent can tighten before a human ever looks.
func (p *Plan) Lint() []Warning {
	var out []Warning
	out = append(out, longSentences(p)...)
	out = append(out, dangerInflation(p)...)
	out = append(out, proseRuns(p)...)
	return out
}

// Only the fields a reviewer reads as sentences; a schema note or a code annotation is a label.
func proseOf(b Block) []string {
	switch b.Type {
	case BlockNote:
		return []string{payloadOf[notePayload](b).Text}
	case BlockQuote:
		return []string{payloadOf[quotePayload](b).Text}
	case BlockListItem:
		return []string{payloadOf[listItemPayload](b).Text}
	case BlockCallout:
		return []string{payloadOf[calloutPayload](b).Text}
	case BlockOpenQuestion:
		var out []string
		for _, q := range payloadOf[openQuestionPayload](b).Questions {
			out = append(out, q.Question)
		}
		return out
	default:
		return nil
	}
}

// Inline code counts as one word however long it is: `AccountTransaction.OrderLegID` is a name a
// reader takes in at a glance, and counting its parts would flag precise prose as unreadable.
var inlineCode = regexp.MustCompile("`[^`]*`")

var sentenceEnd = regexp.MustCompile(`[.!?]+[\s]+`)

func longSentences(p *Plan) []Warning {
	var out []Warning
	for _, block := range p.Blocks {
		for _, text := range proseOf(block) {
			for _, sentence := range sentenceEnd.Split(inlineCode.ReplaceAllString(text, "X"), -1) {
				words := len(strings.Fields(sentence))
				if words > MaxReadableSentence {
					out = append(out, Warning{
						BlockID: block.ID,
						Rule:    "long_sentence",
						Message: fmt.Sprintf(
							"a sentence runs to %d words; under %d is where a reviewer still takes it in whole",
							words, MaxReadableSentence),
					})
					break
				}
			}
		}
	}
	return out
}

func dangerInflation(p *Plan) []Warning {
	var dangers []string
	for _, block := range p.Blocks {
		if block.Type == BlockCallout && payloadOf[calloutPayload](block).Tone == "danger" {
			dangers = append(dangers, block.ID)
		}
	}
	if len(dangers) <= MaxDangerCallouts {
		return nil
	}
	return []Warning{{
		Rule: "danger_inflation",
		Message: fmt.Sprintf(
			"%d danger callouts (%s); if everything is red nothing is, so keep danger for what loses money, auth or data and drop the rest to warning",
			len(dangers), strings.Join(dangers, ", ")),
	}}
}

// A heading, a divider or any structured block breaks the run: they are what the eye lands on.
func proseRuns(p *Plan) []Warning {
	var out []Warning
	run := 0
	for _, block := range p.Blocks {
		switch block.Type {
		case BlockNote, BlockQuote, BlockCallout:
			run++
			if run == MaxProseRun+1 {
				out = append(out, Warning{
					BlockID: block.ID,
					Rule:    "prose_run",
					Message: fmt.Sprintf(
						"%d prose blocks in a row; a reviewer skims a wall of text, so put a diagram, data_model, code, diff or file_tree between them",
						run),
				})
			}
		default:
			run = 0
		}
	}
	return out
}
