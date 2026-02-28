package plain

import (
	"bufio"
	"bytes"

	"repoloc/internal/domain/model"
	"repoloc/internal/domain/ports"
)

type Analyzer struct{}

func New() *Analyzer { return &Analyzer{} }

var _ ports.AnalyzerPort = (*Analyzer)(nil)

func (a *Analyzer) AnalyzeCount(content []byte, lang model.Language, mode model.Mode) ([]ports.CountSection, error) {
	// Plain text rule:
	// - total lines + blank lines only
	// - comment lines are always 0
	// - func mode behaves the same as file mode
	total := 0
	blank := 0

	sc := bufio.NewScanner(bytes.NewReader(content))
	for sc.Scan() {
		total++
		line := sc.Text()
		if len(bytes.TrimSpace([]byte(line))) == 0 {
			blank++
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	metrics := model.CountMetrics{
		Total:   total,
		Blank:   blank,
		Comment: 0,
		Code:    total - blank,
	}
	return []ports.CountSection{
		{FunctionName: "", Metrics: metrics},
	}, nil
}
