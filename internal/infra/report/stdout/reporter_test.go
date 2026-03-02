package stdout

import (
	"bytes"
	"strings"
	"testing"

	"repoloc/internal/domain/model"
)

func TestWriteCount_RecordsOnlyOmitsMeta(t *testing.T) {
	buf := &bytes.Buffer{}
	r := New(true)
	r.w = buf

	err := r.WriteCount(model.CountMeta{
		DirectoryName: "repo",
		Branch:        "main",
		CommitID:      "abc",
	}, model.ModeFile, []model.CountRecord{{
		FilePath: "a.go",
		Metrics: model.CountMetrics{
			Total: 1,
			Code:  1,
		},
	}})
	if err != nil {
		t.Fatalf("WriteCount returned error: %v", err)
	}

	out := buf.String()
	if strings.Contains(out, "# meta") || strings.Contains(out, "directory:") {
		t.Fatalf("meta block must be omitted: %q", out)
	}
	if !strings.Contains(out, "file_path\ttotal\tblank\tcomment\tcode") {
		t.Fatalf("header missing: %q", out)
	}
}
