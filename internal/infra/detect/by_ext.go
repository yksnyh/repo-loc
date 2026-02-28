package detect

import (
	"path/filepath"
	"strings"

	"repoloc/internal/domain/model"
)

type ByExtDetector struct{}

func NewByExtDetector() *ByExtDetector { return &ByExtDetector{} }

func (d *ByExtDetector) Detect(path string) model.Language {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".java":
		return model.LangJava
	case ".kt":
		return model.LangKotlin
	case ".swift":
		return model.LangSwift
	case ".jsp":
		return model.LangJSP
	case ".xml":
		return model.LangXML
	case ".html", ".htm":
		return model.LangHTML
	case ".ts", ".tsx":
		return model.LangTypeScript
	case ".js", ".mjs", ".cjs":
		return model.LangJavaScript
	case ".json":
		return model.LangJSON
	case ".yaml", ".yml":
		return model.LangYAML
	default:
		return model.LangPlainText
	}
}
