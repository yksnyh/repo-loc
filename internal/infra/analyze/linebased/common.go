package linebased

import (
	"strings"

	"repoloc/internal/domain/rules"
)

// CountLines counts total/blank/comment lines with a small state machine for block comments.
func CountLines(lines []string, rule rules.CommentRule) (total, blank, comment int) {
	inBlock := false

	for _, raw := range lines {
		total++

		line := strings.TrimSpace(raw)
		if line == "" {
			blank++
			continue
		}

		// If already in block comment
		if rule.HasBlock && inBlock {
			comment++
			if strings.Contains(line, rule.BlockEnd) {
				inBlock = false
			}
			continue
		}

		// line comment
		for _, p := range rule.LinePrefixes {
			if strings.HasPrefix(line, p) {
				comment++
				goto next
			}
		}

		// block comment starts
		if rule.HasBlock && rule.BlockStart != "" && strings.Contains(line, rule.BlockStart) {
			// Treat the line as comment (simplification).
			comment++
			// If end not on same line, enter block
			if !strings.Contains(line, rule.BlockEnd) {
				inBlock = true
			}
			goto next
		}

	next:
		continue
	}

	return total, blank, comment
}
