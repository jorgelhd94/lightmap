package plan

import "fmt"

// assertLinearExtension holds the rule that replaced the topological sort: the document order is
// the order, and a step may only appear after every step it depends on. A cycle can never be a
// linear extension, so this subsumes cycle detection.
func assertLinearExtension(steps []StepDraft) error {
	index := make(map[string]int, len(steps))
	title := make(map[string]string, len(steps))
	for i, s := range steps {
		index[s.ID] = i
		title[s.ID] = s.Title
	}

	var c validationCollector
	for i, s := range steps {
		for _, parent := range s.ParentIDs {
			at, known := index[parent]
			if !known || at < i {
				continue
			}
			c.addCause(
				fmt.Sprintf("steps[%d].parents", i),
				fmt.Sprintf("%q must come before %q in the document", label(title[parent], parent), label(s.Title, s.ID)),
				ErrCycle,
			)
		}
	}
	return c.result()
}

func label(title, id string) string {
	if title == "" {
		return id
	}
	return title
}

// movedIDs reports the smallest set of ids whose position changed: everything outside the
// longest common subsequence. Reordering one block must read as one change, not as a cascade.
func movedIDs(before, after []string) []string {
	kept := longestCommonSubsequence(commonPrefixFilter(before, after), commonPrefixFilter(after, before))

	inLCS := make(map[string]bool, len(kept))
	for _, id := range kept {
		inLCS[id] = true
	}

	survives := make(map[string]bool, len(before))
	for _, id := range before {
		survives[id] = true
	}

	var moved []string
	for _, id := range after {
		if survives[id] && !inLCS[id] {
			moved = append(moved, id)
		}
	}
	return moved
}

// Only ids present on both sides can have moved; an insertion must not push its neighbours out.
func commonPrefixFilter(ids, other []string) []string {
	present := make(map[string]bool, len(other))
	for _, id := range other {
		present[id] = true
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if present[id] {
			out = append(out, id)
		}
	}
	return out
}

func longestCommonSubsequence(a, b []string) []string {
	table := make([][]int, len(a)+1)
	for i := range table {
		table[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				table[i][j] = table[i+1][j+1] + 1
				continue
			}
			table[i][j] = max(table[i+1][j], table[i][j+1])
		}
	}

	out := make([]string, 0, min(len(a), len(b)))
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			out = append(out, a[i])
			i++
			j++
		case table[i+1][j] >= table[i][j+1]:
			i++
		default:
			j++
		}
	}
	return out
}
