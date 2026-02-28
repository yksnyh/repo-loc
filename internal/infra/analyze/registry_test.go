package analyze

import (
	"testing"

	"repoloc/internal/domain/model"
)

func TestRegistryUsesLanguageSpecificAnalyzer(t *testing.T) {
	registry := NewRegistry()
	content := []byte("// comment\nfunction alpha() {\n  return 1;\n}\n")

	sections, err := registry.Get(model.LangJavaScript).AnalyzeCount(content, model.LangJavaScript, model.ModeFile)
	if err != nil {
		t.Fatalf("AnalyzeCount returned error: %v", err)
	}

	got := sections[0].Metrics
	if got.Total != 4 || got.Comment != 1 || got.Blank != 0 || got.Code != 3 {
		t.Fatalf("unexpected metrics: %+v", got)
	}
}
