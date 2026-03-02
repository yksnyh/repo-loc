package count

import (
	"os"
	"path/filepath"
	"testing"

	"repoloc/internal/domain/model"
	"repoloc/internal/infra/analyze"
	"repoloc/internal/infra/detect"
	"repoloc/internal/infra/fs"
)

type stubGit struct{}

func (stubGit) IsRepo(root string) bool                        { return false }
func (stubGit) CurrentBranch(root string) (string, error)      { return "", nil }
func (stubGit) HeadCommit(root string) (string, error)         { return "", nil }
func (stubGit) ResolveCommit(root, ref string) (string, error) { return "", nil }
func (stubGit) Diff(root, from, to string) ([]byte, error)     { return nil, nil }

type captureReporter struct {
	meta    model.CountMeta
	mode    model.Mode
	records []model.CountRecord
}

func (r *captureReporter) WriteCount(meta model.CountMeta, mode model.Mode, records []model.CountRecord) error {
	r.meta = meta
	r.mode = mode
	r.records = append([]model.CountRecord(nil), records...)
	return nil
}

func (r *captureReporter) WriteDiff(meta model.DiffMeta, mode model.Mode, records []model.DiffRecord) error {
	return nil
}

func TestRun_WithFileRootCountsSingleFile(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "sample.js")
	content := "// comment\nfunction alpha() {\n  return 1;\n}\n"
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	reporter := &captureReporter{}
	svc := NewService(Deps{
		Git:       stubGit{},
		Walker:    fs.NewWalker(),
		Detector:  detect.NewByExtDetector(),
		Analyzers: analyze.NewRegistry(),
		Reporter:  reporter,
	})

	if err := svc.Run(Input{Root: filePath, Mode: model.ModeFile}); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if reporter.mode != model.ModeFile {
		t.Fatalf("mode=%q want %q", reporter.mode, model.ModeFile)
	}
	if reporter.meta.DirectoryName != "sample.js" {
		t.Fatalf("DirectoryName=%q want sample.js", reporter.meta.DirectoryName)
	}
	if len(reporter.records) != 1 {
		t.Fatalf("len(records)=%d want 1", len(reporter.records))
	}

	record := reporter.records[0]
	if record.FilePath != "sample.js" {
		t.Fatalf("FilePath=%q want sample.js", record.FilePath)
	}
	if record.Metrics.Total != 4 || record.Metrics.Comment != 1 || record.Metrics.Code != 3 {
		t.Fatalf("unexpected metrics: %+v", record.Metrics)
	}
}
