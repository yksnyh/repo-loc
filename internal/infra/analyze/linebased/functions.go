package linebased

import (
	"regexp"
	"slices"
	"strings"
)

var controlKeywords = []string{
	"catch",
	"do",
	"else",
	"for",
	"if",
	"switch",
	"try",
	"while",
	"when",
}

type RegexExtractor struct {
	patterns []*regexp.Regexp
	maxLines int
}

func NewRegexExtractor(maxLines int, patterns ...*regexp.Regexp) *RegexExtractor {
	if maxLines <= 0 {
		maxLines = 6
	}
	return &RegexExtractor{
		patterns: patterns,
		maxLines: maxLines,
	}
}

func (e *RegexExtractor) Extract(lines []string) []FunctionRange {
	var ranges []FunctionRange

	start := -1
	signatureLines := make([]string, 0, e.maxLines)
	inFunction := false
	functionStart := -1
	functionName := ""
	braceDepth := 0

	resetCandidate := func() {
		start = -1
		signatureLines = signatureLines[:0]
	}

	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)

		if inFunction {
			braceDepth += braceDelta(raw)
			if braceDepth <= 0 {
				ranges = append(ranges, FunctionRange{
					Name:  functionName,
					Start: functionStart,
					End:   i + 1,
				})
				inFunction = false
				functionStart = -1
				functionName = ""
				braceDepth = 0
			}
			continue
		}

		if start == -1 {
			if !looksLikeFunctionStart(trimmed) {
				continue
			}
			start = i
			signatureLines = append(signatureLines, trimmed)
		} else {
			if trimmed == "" || strings.HasPrefix(trimmed, "@") {
				resetCandidate()
				if !looksLikeFunctionStart(trimmed) {
					continue
				}
				start = i
				signatureLines = append(signatureLines, trimmed)
			} else {
				signatureLines = append(signatureLines, trimmed)
			}
		}

		joined := strings.Join(signatureLines, " ")
		if name, ok := e.match(joined); ok {
			if strings.Contains(joined, "{") {
				inFunction = true
				functionStart = start
				functionName = name
				braceDepth = braceDelta(strings.Join(lines[start:i+1], "\n"))
				resetCandidate()
				if braceDepth <= 0 {
					ranges = append(ranges, FunctionRange{
						Name:  functionName,
						Start: functionStart,
						End:   i + 1,
					})
					inFunction = false
					functionStart = -1
					functionName = ""
					braceDepth = 0
				}
			}
			continue
		}

		if shouldResetCandidate(trimmed, joined, i-start+1, e.maxLines) {
			resetCandidate()
		}
	}

	return ranges
}

func (e *RegexExtractor) match(signature string) (string, bool) {
	for _, pattern := range e.patterns {
		m := pattern.FindStringSubmatch(signature)
		if len(m) < 2 {
			continue
		}
		name := strings.TrimSpace(m[1])
		if name == "" || slices.Contains(controlKeywords, name) {
			continue
		}
		return name, true
	}
	return "", false
}

func looksLikeFunctionStart(line string) bool {
	if line == "" {
		return false
	}
	if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "*") {
		return false
	}
	for _, keyword := range controlKeywords {
		if strings.HasPrefix(line, keyword+" ") || strings.HasPrefix(line, keyword+"(") {
			return false
		}
	}
	return strings.Contains(line, "(") || strings.Contains(line, "=>")
}

func shouldResetCandidate(line string, joined string, count int, maxLines int) bool {
	if count >= maxLines {
		return true
	}
	if strings.Contains(line, ";") && !strings.Contains(joined, "=>") && !strings.Contains(line, "{") {
		return true
	}
	return false
}

func braceDelta(s string) int {
	return strings.Count(s, "{") - strings.Count(s, "}")
}
