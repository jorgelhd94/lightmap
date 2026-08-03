package plan

// Section groups plan-level blocks so the document reads as chapters rather than one column.
type Section struct {
	ID    string
	Label string
}

// SectionBlocks is one chapter of the document with the blocks that landed in it.
type SectionBlocks struct {
	Section
	Blocks []Block
}

var sectionGroups = []struct {
	Section
	types []BlockType
}{
	{Section{"decisions", "Decisions"}, []BlockType{BlockOpenQuestion}},
	{Section{"context", "Context"}, []BlockType{BlockCallout, BlockNote, BlockRisk}},
	{Section{"architecture", "Architecture"}, []BlockType{BlockDiagram, BlockFlowRef}},
	{Section{"data-model", "Data model"}, []BlockType{BlockDataModel}},
	{Section{"api", "API"}, []BlockType{BlockAPIContract}},
	{Section{"files", "Files"}, []BlockType{BlockFileTree, BlockFileMap}},
	{Section{"reference", "Reference"}, []BlockType{BlockCode, BlockDiff}},
}

// SectionOf answers where a plan-level block belongs. An unmapped type falls into Context.
func SectionOf(kind BlockType) Section {
	for _, group := range sectionGroups {
		for _, candidate := range group.types {
			if candidate == kind {
				return group.Section
			}
		}
	}
	return Section{"context", "Context"}
}

// PlanSections groups the plan-level blocks, ordered by first appearance so the author's
// sequence survives the grouping.
func (p *Plan) PlanSections() []SectionBlocks {
	var out []SectionBlocks
	index := map[string]int{}

	for _, block := range p.Blocks {
		if block.StepID != "" {
			continue
		}
		section := SectionOf(block.Type)
		at, seen := index[section.ID]
		if !seen {
			index[section.ID] = len(out)
			out = append(out, SectionBlocks{Section: section})
			at = len(out) - 1
		}
		out[at].Blocks = append(out[at].Blocks, block)
	}
	return out
}
