package ports

import "repoloc/internal/domain/model"

// CountSection is the unit returned from analyzers.
// file mode: exactly one section with FunctionName="".
// func mode: function sections + one "outside function" section with FunctionName="".
type CountSection struct {
	FunctionName string
	Metrics      model.CountMetrics
}

type AnalyzerPort interface {
	AnalyzeCount(content []byte, lang model.Language, mode model.Mode) ([]CountSection, error)
}

// AnalyzerRegistry picks analyzer by language.
type AnalyzerRegistry interface {
	Get(lang model.Language) AnalyzerPort
}
