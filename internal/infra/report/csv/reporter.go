package csv

import (
	"encoding/csv"
	"os"
	"sort"
	"strconv"

	"repoloc/internal/domain/model"
	"repoloc/internal/infra/report/format"
)

type Reporter struct {
	path        string
	recordsOnly bool
}

func New(path string, recordsOnly bool) *Reporter {
	return &Reporter{path: path, recordsOnly: recordsOnly}
}

func (r *Reporter) WriteCount(meta model.CountMeta, mode model.Mode, records []model.CountRecord) error {
	f, err := os.Create(r.path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if !r.recordsOnly {
		_ = w.Write([]string{"directory", meta.DirectoryName})
		_ = w.Write([]string{"branch", meta.Branch})
		_ = w.Write([]string{"commit", meta.CommitID})
		_ = w.Write([]string{})
	}

	// header
	_ = w.Write(format.CountHeader(mode))

	sort.Slice(records, func(i, j int) bool {
		if records[i].FilePath == records[j].FilePath {
			return records[i].FunctionName < records[j].FunctionName
		}
		return records[i].FilePath < records[j].FilePath
	})

	for _, rec := range records {
		m := rec.Metrics
		if mode == model.ModeFunc {
			_ = w.Write([]string{
				rec.FilePath,
				rec.FunctionName,
				strconv.Itoa(m.Total),
				strconv.Itoa(m.Blank),
				strconv.Itoa(m.Comment),
				strconv.Itoa(m.Code),
			})
		} else {
			_ = w.Write([]string{
				rec.FilePath,
				strconv.Itoa(m.Total),
				strconv.Itoa(m.Blank),
				strconv.Itoa(m.Comment),
				strconv.Itoa(m.Code),
			})
		}
	}

	return w.Error()
}

func (r *Reporter) WriteDiff(meta model.DiffMeta, mode model.Mode, records []model.DiffRecord) error {
	f, err := os.Create(r.path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if !r.recordsOnly {
		_ = w.Write([]string{"directory", meta.DirectoryName})
		_ = w.Write([]string{"before_branch", meta.BeforeBranch})
		_ = w.Write([]string{"before_commit", meta.BeforeCommitID})
		_ = w.Write([]string{"after_branch", meta.AfterBranch})
		_ = w.Write([]string{"after_commit", meta.AfterCommitID})
		_ = w.Write([]string{})
	}

	// header
	_ = w.Write(format.DiffHeader(mode))

	sort.Slice(records, func(i, j int) bool {
		if records[i].FilePath == records[j].FilePath {
			return records[i].FunctionName < records[j].FunctionName
		}
		return records[i].FilePath < records[j].FilePath
	})

	for _, rec := range records {
		m := rec.Metrics
		if mode == model.ModeFunc {
			_ = w.Write([]string{
				rec.FilePath,
				rec.FunctionName,
				strconv.Itoa(m.Added),
				strconv.Itoa(m.Modified),
				strconv.Itoa(m.Deleted),
				strconv.Itoa(m.AddedCode),
				strconv.Itoa(m.ModifiedCode),
				strconv.Itoa(m.DeletedCode),
			})
		} else {
			_ = w.Write([]string{
				rec.FilePath,
				strconv.Itoa(m.Added),
				strconv.Itoa(m.Modified),
				strconv.Itoa(m.Deleted),
				strconv.Itoa(m.AddedCode),
				strconv.Itoa(m.ModifiedCode),
				strconv.Itoa(m.DeletedCode),
			})
		}
	}

	return w.Error()
}
