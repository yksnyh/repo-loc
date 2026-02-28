package linebased

import (
	"testing"

	"repoloc/internal/domain/rules"
)

func TestCountLines_CStyle(t *testing.T) {
	lines := []string{
		"",
		"  ",
		"// comment",
		"code",
		"/* block",
		"still block",
		"end */ code",
	}
	total, blank, comment := CountLines(lines, rules.RuleCStyle)
	if total != 7 || blank != 2 || comment != 4 {
		t.Fatalf("got total=%d blank=%d comment=%d", total, blank, comment)
	}
}
