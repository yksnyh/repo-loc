package linebased

import (
	"strings"

	"repoloc/internal/domain/model"
	"repoloc/internal/domain/ports"
	"repoloc/internal/domain/rules"
)

type FunctionRange struct {
	Name  string
	Start int
	End   int
}

type FunctionExtractor interface {
	Extract(lines []string) []FunctionRange
}

type Analyzer struct {
	commentRule rules.CommentRule
	extractor   FunctionExtractor
}

func NewAnalyzer(commentRule rules.CommentRule, extractor FunctionExtractor) *Analyzer {
	return &Analyzer{
		commentRule: commentRule,
		extractor:   extractor,
	}
}

var _ ports.AnalyzerPort = (*Analyzer)(nil)

func (a *Analyzer) AnalyzeCount(content []byte, _ model.Language, mode model.Mode) ([]ports.CountSection, error) {
	lines := splitLines(content)
	if mode != model.ModeFunc || a.extractor == nil {
		return []ports.CountSection{{
			FunctionName: "",
			Metrics:      buildMetrics(lines, a.commentRule),
		}}, nil
	}

	ranges := a.extractor.Extract(lines)
	if len(ranges) == 0 {
		return []ports.CountSection{{
			FunctionName: "",
			Metrics:      buildMetrics(lines, a.commentRule),
		}}, nil
	}

	sections := make([]ports.CountSection, 0, len(ranges)+1)
	outsideLines := make([]string, 0, len(lines))
	cursor := 0

	for _, fn := range ranges {
		if fn.Start < cursor || fn.Start >= len(lines) {
			continue
		}
		if fn.End > len(lines) {
			fn.End = len(lines)
		}
		if fn.End <= fn.Start {
			continue
		}

		outsideLines = append(outsideLines, lines[cursor:fn.Start]...)
		sections = append(sections, ports.CountSection{
			FunctionName: fn.Name,
			Metrics:      buildMetrics(lines[fn.Start:fn.End], a.commentRule),
		})
		cursor = fn.End
	}
	outsideLines = append(outsideLines, lines[cursor:]...)

	return append([]ports.CountSection{{
		FunctionName: "",
		Metrics:      buildMetrics(outsideLines, a.commentRule),
	}}, sections...), nil
}

func buildMetrics(lines []string, rule rules.CommentRule) model.CountMetrics {
	total, blank, comment := CountLines(lines, rule)
	return model.CountMetrics{
		Total:   total,
		Blank:   blank,
		Comment: comment,
		Code:    total - blank - comment,
	}
}

func splitLines(content []byte) []string {
	text := string(content)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return nil
	}
	if strings.HasSuffix(text, "\n") {
		text = text[:len(text)-1]
	}
	if text == "" {
		return []string{""}
	}
	return strings.Split(text, "\n")
}
