package document

import (
	"slices"
	"strconv"
	"strings"
)

func blockHeading(content Content) (Heading, bool) {
	switch h := content.(type) {
	case Heading:
		return h, true
	case *Heading:
		return *h, true
	default:
		return Heading{}, false
	}
}

// Quiet numbers the ranks actually used in each page, column, callout or table cell.
// A folded section still contributes to the numbers of the visible headings after it.
func headingNumbers(root Blocks) map[*Block]string {
	numbers := make(map[*Block]string)
	scopes := []Blocks{root}
	for len(scopes) > 0 {
		list := scopes[len(scopes)-1]
		scopes = scopes[:len(scopes)-1]
		var headings []*Block
		var levels []int
		var visit func(Blocks)
		visit = func(blocks Blocks) {
			for _, b := range blocks {
				if b == nil {
					continue
				}
				if h, ok := blockHeading(b.Content); ok && h.AutoNumber {
					headings = append(headings, b)
					levels = append(levels, h.Level)
				}
				switch content := b.Content.(type) {
				case Callout, *Callout, Column, *Column:
					scopes = append(scopes, b.Children)
					continue
				case *Table:
					for _, cell := range content.origins() {
						scopes = append(scopes, cell.Blocks)
					}
				}
				visit(b.Children)
			}
		}
		visit(list)
		slices.Sort(levels)
		levels = slices.Compact(levels)
		var sequence []int
		for _, b := range headings {
			h, _ := blockHeading(b.Content)
			level, _ := slices.BinarySearch(levels, h.Level)
			depth := level + 1
			if len(sequence) >= depth {
				sequence = sequence[:depth]
				sequence[level]++
			} else {
				for len(sequence) < depth {
					sequence = append(sequence, 1)
				}
			}
			var parts []string
			for _, n := range sequence {
				parts = append(parts, strconv.Itoa(n))
			}
			prefix := strings.Join(parts, ".")
			if depth == 1 {
				prefix += "."
			}
			numbers[b] = prefix + "  "
		}
	}
	return numbers
}
