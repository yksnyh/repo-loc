package csv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"repoloc/internal/domain/model"
)

func TestWriteCount_RecordsOnlyOmitsMeta(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "out.csv")
	r := New(path, true)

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

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}

	out := string(b)
	if strings.Contains(out, "directory,repo") || strings.Contains(out, "branch,main") {
		t.Fatalf("meta block must be omitted: %q", out)
	}
	if !strings.HasPrefix(out, "file_path,total,blank,comment,code") {
		t.Fatalf("header must start file records: %q", out)
	}
}
