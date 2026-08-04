package plan

// Section is a heading and everything it covers: the blocks under it, then the sections nested
// beneath. It is derived from the block list on every read and never stored, which is what keeps
// the document and its structure from ever disagreeing.
type Section struct {
	// Heading is nil for the preamble — whatever a plan says before it names its first part.
	Heading     *Block
	Blocks      []Block
	Subsections []Section
}

// Title is the heading's text, empty for the preamble.
func (s Section) Title() string {
	if s.Heading == nil {
		return ""
	}
	payload, err := decodePayload[headingPayload](s.Heading.Payload)
	if err != nil {
		return ""
	}
	return payload.Text
}

// Level is the heading's level, 0 for the preamble.
func (s Section) Level() int {
	if s.Heading == nil {
		return 0
	}
	payload, err := decodePayload[headingPayload](s.Heading.Payload)
	if err != nil {
		return 0
	}
	return payload.Level
}

// Outline groups the plan's blocks under the headings that name them. A heading opens a section
// that runs until the next heading of the same or a shallower level, so a subsection ends its
// parent no more than a paragraph does.
func (p *Plan) Outline() []Section {
	at := 0
	preamble := Section{Blocks: runOfBlocks(p.Blocks, &at)}

	sections := sectionsUnder(p.Blocks, &at, 0)
	if len(preamble.Blocks) == 0 {
		return sections
	}
	return append([]Section{preamble}, sections...)
}

// SectionOf reports the innermost section a block belongs to, which for a heading is the section
// it opens rather than the one it sits in.
func (p *Plan) SectionOf(blockID string) (Section, bool) {
	return findSection(p.Outline(), blockID)
}

func findSection(sections []Section, blockID string) (Section, bool) {
	for _, s := range sections {
		if s.Heading != nil && s.Heading.ID == blockID {
			return s, true
		}
		if found, ok := findSection(s.Subsections, blockID); ok {
			return found, true
		}
		for _, block := range s.Blocks {
			if block.ID == blockID {
				return s, true
			}
		}
	}
	return Section{}, false
}

func sectionsUnder(blocks []Block, at *int, parent int) []Section {
	var out []Section
	for *at < len(blocks) {
		level := headingLevelOf(blocks[*at])
		if level == 0 || level <= parent {
			return out
		}
		heading := blocks[*at]
		*at++

		section := Section{Heading: &heading, Blocks: runOfBlocks(blocks, at)}
		section.Subsections = sectionsUnder(blocks, at, level)
		out = append(out, section)
	}
	return out
}

func runOfBlocks(blocks []Block, at *int) []Block {
	var out []Block
	for *at < len(blocks) && headingLevelOf(blocks[*at]) == 0 {
		out = append(out, blocks[*at])
		*at++
	}
	return out
}

func headingLevelOf(b Block) int {
	if b.Type != BlockHeading {
		return 0
	}
	payload, err := decodePayload[headingPayload](b.Payload)
	if err != nil {
		return 0
	}
	return payload.Level
}
