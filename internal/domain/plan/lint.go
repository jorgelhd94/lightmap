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
	// Past this a paragraph is a section, and a section wants a heading and a block of its own.
	MaxParagraphSentences = 6
	// Emphasis is a pointer. When most blocks carry one, it points at the whole document.
	MaxEmphasisShare = 0.5
	// Below this there is no habit to report, only a short plan that happens to use bold.
	MinEmphasisSample = 4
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
	out = append(out, denseParagraphs(p)...)
	out = append(out, compoundItems(p)...)
	out = append(out, dangerInflation(p)...)
	out = append(out, emphasisInflation(p)...)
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

// Sentences the way a reader counts them, with identifiers folded away first so a path or a
// version number is not mistaken for a full stop.
func sentencesIn(text string) []string {
	var out []string
	for _, s := range sentenceEnd.Split(inlineCode.ReplaceAllString(text, "X"), -1) {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

func denseParagraphs(p *Plan) []Warning {
	var out []Warning
	for _, block := range p.Blocks {
		if block.Type != BlockNote && block.Type != BlockQuote {
			continue
		}
		for _, text := range proseOf(block) {
			if n := len(sentencesIn(text)); n > MaxParagraphSentences {
				out = append(out, Warning{
					BlockID: block.ID,
					Rule:    "dense_paragraph",
					Message: fmt.Sprintf(
						"%d sentences in one block; past %d it is a section, so split it or give the second half a heading of its own",
						n, MaxParagraphSentences),
				})
			}
		}
	}
	return out
}

func compoundItems(p *Plan) []Warning {
	var out []Warning
	for _, block := range p.Blocks {
		if block.Type != BlockListItem {
			continue
		}
		for _, text := range proseOf(block) {
			if len(sentencesIn(text)) > 1 {
				out = append(out, Warning{
					BlockID: block.ID,
					Rule:    "compound_item",
					Message: "an item carrying more than one sentence; a bullet is one thing, so split it or move the second half into the note beside the list",
				})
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

var emphasised = regexp.MustCompile(`\*\*[^*\n]+\*\*`)

// The same argument as dangerInflation one level down. Emphasis is a pointer, and a document where
// most blocks carry one is pointing at itself — the reader stops seeing bold as meaning anything.
func emphasisInflation(p *Plan) []Warning {
	var out []Warning
	prose, marked := 0, 0

	for _, block := range p.Blocks {
		texts := proseOf(block)
		if len(texts) == 0 || block.Type == BlockOpenQuestion {
			continue
		}
		prose++

		runs := 0
		for _, text := range texts {
			runs += len(emphasised.FindAllString(inlineCode.ReplaceAllString(text, "X"), -1))
		}
		if runs > 0 {
			marked++
		}
		if runs > 1 {
			out = append(out, Warning{
				BlockID: block.ID,
				Rule:    "emphasis_inflation",
				Message: fmt.Sprintf(
					"%d emphasised runs in one block; bold marks the one phrase they must not miss, and a second one cancels the first",
					runs),
			})
		}
	}

	if prose >= MinEmphasisSample && float64(marked) > float64(prose)*MaxEmphasisShare {
		out = append(out, Warning{
			Rule: "emphasis_inflation",
			Message: fmt.Sprintf(
				"%d of %d prose blocks use bold; when most of them do it stops pointing at anything, so keep it for the phrases a reviewer must not miss",
				marked, prose),
		})
	}
	return out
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
