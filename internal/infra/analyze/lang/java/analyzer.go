package java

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
	regexp.MustCompile(`(?:public|protected|private|static|final|native|synchronized|abstract|default|strictfp|\s)+[A-Za-z_$][\w$<>\[\], ?]*\s+([A-Za-z_$][\w$]*)\s*\([^;{}]*\)\s*(?:throws [^{]+)?\{`),
	regexp.MustCompile(`(?:public|protected|private|\s)+([A-Za-z_$][\w$]*)\s*\([^;{}]*\)\s*(?:throws [^{]+)?\{`),
)

func New() *Analyzer {
	return &Analyzer{
		Analyzer: linebased.NewAnalyzer(rules.RuleCStyle, functionExtractor),
	}
}
