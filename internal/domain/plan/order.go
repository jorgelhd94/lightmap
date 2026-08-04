package plan

// movedIDs reports the smallest set of ids whose position changed: everything outside the
// longest common subsequence. Reordering one block must read as one change, not as a cascade.
func movedIDs(before, after []string) []string {
	kept := longestCommonSubsequence(commonFilter(before, after), commonFilter(after, before))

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
func commonFilter(ids, other []string) []string {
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
