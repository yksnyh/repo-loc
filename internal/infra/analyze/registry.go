package analyze

import (
	"repoloc/internal/domain/model"
	"repoloc/internal/domain/ports"
	"repoloc/internal/infra/analyze/plain"
)

type Registry struct {
	plain ports.AnalyzerPort
	// Later: map[model.Language]ports.AnalyzerPort
}

func NewRegistry() *Registry {
	return &Registry{
		plain: plain.New(),
	}
}

func (r *Registry) Get(lang model.Language) ports.AnalyzerPort {
	// For now, everything uses plain analyzer.
	// Later: switch by lang and return language-specific analyzers.
	return r.plain
}
