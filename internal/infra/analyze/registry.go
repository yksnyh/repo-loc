package analyze

import (
	"repoloc/internal/domain/model"
	"repoloc/internal/domain/ports"
	"repoloc/internal/infra/analyze/lang/html"
	"repoloc/internal/infra/analyze/lang/java"
	"repoloc/internal/infra/analyze/lang/javascript"
	"repoloc/internal/infra/analyze/lang/json"
	"repoloc/internal/infra/analyze/lang/jsp"
	"repoloc/internal/infra/analyze/lang/kotlin"
	"repoloc/internal/infra/analyze/lang/swift"
	"repoloc/internal/infra/analyze/lang/typescript"
	"repoloc/internal/infra/analyze/lang/xml"
	"repoloc/internal/infra/analyze/lang/yaml"
	"repoloc/internal/infra/analyze/plain"
)

type Registry struct {
	analyzers map[model.Language]ports.AnalyzerPort
	plain     ports.AnalyzerPort
}

func NewRegistry() *Registry {
	plainAnalyzer := plain.New()
	return &Registry{
		plain: plainAnalyzer,
		analyzers: map[model.Language]ports.AnalyzerPort{
			model.LangJava:       java.New(),
			model.LangKotlin:     kotlin.New(),
			model.LangSwift:      swift.New(),
			model.LangJSP:        jsp.New(),
			model.LangXML:        xml.New(),
			model.LangHTML:       html.New(),
			model.LangTypeScript: typescript.New(),
			model.LangJavaScript: javascript.New(),
			model.LangJSON:       json.New(),
			model.LangYAML:       yaml.New(),
		},
	}
}

func (r *Registry) Get(lang model.Language) ports.AnalyzerPort {
	if analyzer, ok := r.analyzers[lang]; ok {
		return analyzer
	}
	return r.plain
}
