package linebased

import (
	"regexp"
	"testing"

	"repoloc/internal/domain/model"
	"repoloc/internal/domain/rules"
)

func TestAnalyzer_FileModeCountsComments(t *testing.T) {
	analyzer := NewAnalyzer(rules.RuleYAML, nil)
	content := []byte("# comment\nname: repoloc\n\n# another\n")

	sections, err := analyzer.AnalyzeCount(content, model.LangYAML, model.ModeFile)
	if err != nil {
		t.Fatalf("AnalyzeCount returned error: %v", err)
	}
	if len(sections) != 1 {
		t.Fatalf("len(sections)=%d want 1", len(sections))
	}

	got := sections[0].Metrics
	if got.Total != 4 || got.Blank != 1 || got.Comment != 2 || got.Code != 1 {
		t.Fatalf("unexpected metrics: %+v", got)
	}
}

func TestAnalyzer_FuncModeSplitsFunctionsAndOutside(t *testing.T) {
	analyzer := NewAnalyzer(
		rules.RuleCStyle,
		NewRegexExtractor(
			4,
			regexp.MustCompile(`\bfunction\s+([A-Za-z_$][\w$]*)\s*\(`),
			regexp.MustCompile(`(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s*)?(?:\([^)]*\)|[A-Za-z_$][\w$]*)\s*=>`),
		),
	)

	content := []byte("// header\nfunction alpha() {\n  return 1;\n}\n\nconst beta = () => {\n  return 2;\n}\n")
	sections, err := analyzer.AnalyzeCount(content, model.LangJavaScript, model.ModeFunc)
	if err != nil {
		t.Fatalf("AnalyzeCount returned error: %v", err)
	}
	if len(sections) != 3 {
		t.Fatalf("len(sections)=%d want 3", len(sections))
	}

	if sections[0].FunctionName != "" {
		t.Fatalf("outside section name=%q want empty", sections[0].FunctionName)
	}
	if sections[0].Metrics.Total != 2 || sections[0].Metrics.Comment != 1 || sections[0].Metrics.Blank != 1 {
		t.Fatalf("outside metrics=%+v", sections[0].Metrics)
	}

	if sections[1].FunctionName != "alpha" || sections[1].Metrics.Total != 3 || sections[1].Metrics.Code != 3 {
		t.Fatalf("alpha section=%+v", sections[1])
	}
	if sections[2].FunctionName != "beta" || sections[2].Metrics.Total != 3 || sections[2].Metrics.Code != 3 {
		t.Fatalf("beta section=%+v", sections[2])
	}
}
