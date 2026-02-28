package kotlin

import (
	"regexp"

	"repoloc/internal/domain/rules"
	"repoloc/internal/infra/analyze/linebased"
)

type Analyzer struct {
	*linebased.Analyzer
}

var functionExtractor = linebased.NewRegexExtractor(
	6,
	regexp.MustCompile(`\bfun\s+(?:<[^>]+>\s*)?([A-Za-z_][\w]*)\s*\(`),
)

func New() *Analyzer {
	return &Analyzer{
		Analyzer: linebased.NewAnalyzer(rules.RuleCStyle, functionExtractor),
	}
}
