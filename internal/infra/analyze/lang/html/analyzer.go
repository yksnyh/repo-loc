package html

import (
	"repoloc/internal/domain/rules"
	"repoloc/internal/infra/analyze/linebased"
)

type Analyzer struct {
	*linebased.Analyzer
}

func New() *Analyzer {
	return &Analyzer{
		Analyzer: linebased.NewAnalyzer(rules.RuleXMLStyle, nil),
	}
}
