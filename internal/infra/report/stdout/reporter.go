package stdout

import (
	"fmt"
	"io"
	"os"
	"sort"

	"repoloc/internal/domain/model"
)

type Reporter struct {
	w           io.Writer
	recordsOnly bool
}

func New(recordsOnly bool) *Reporter {
	return &Reporter{w: os.Stdout, recordsOnly: recordsOnly}
}

func (r *Reporter) WriteCount(meta model.CountMeta, mode model.Mode, records []model.CountRecord) error {
	if !r.recordsOnly {
		fmt.Fprintln(r.w, "# meta")
		fmt.Fprintf(r.w, "directory: %s\n", meta.DirectoryName)
		fmt.Fprintf(r.w, "branch: %s\n", meta.Branch)
		fmt.Fprintf(r.w, "commit: %s\n", meta.CommitID)
		fmt.Fprintln(r.w, "")
		fmt.Fprintln(r.w, "# records")
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].FilePath == records[j].FilePath {
			return records[i].FunctionName < records[j].FunctionName
		}
		return records[i].FilePath < records[j].FilePath
	})

	if mode == model.ModeFunc {
		fmt.Fprintln(r.w, "file_path\tfunction_name\ttotal\tblank\tcomment\tcode")
		for _, rec := range records {
			m := rec.Metrics
			fmt.Fprintf(r.w, "%s\t%s\t%d\t%d\t%d\t%d\n", rec.FilePath, rec.FunctionName, m.Total, m.Blank, m.Comment, m.Code)
		}
		return nil
	}

	fmt.Fprintln(r.w, "file_path\ttotal\tblank\tcomment\tcode")
	for _, rec := range records {
		m := rec.Metrics
		fmt.Fprintf(r.w, "%s\t%d\t%d\t%d\t%d\n", rec.FilePath, m.Total, m.Blank, m.Comment, m.Code)
	}
	return nil
}

func (r *Reporter) WriteDiff(meta model.DiffMeta, mode model.Mode, records []model.DiffRecord) error {
	if !r.recordsOnly {
		fmt.Fprintln(r.w, "# meta")
		fmt.Fprintf(r.w, "directory: %s\n", meta.DirectoryName)
		fmt.Fprintf(r.w, "before_branch: %s\n", meta.BeforeBranch)
		fmt.Fprintf(r.w, "before_commit: %s\n", meta.BeforeCommitID)
		fmt.Fprintf(r.w, "after_branch: %s\n", meta.AfterBranch)
		fmt.Fprintf(r.w, "after_commit: %s\n", meta.AfterCommitID)
		fmt.Fprintln(r.w, "")
		fmt.Fprintln(r.w, "# records")
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].FilePath == records[j].FilePath {
			return records[i].FunctionName < records[j].FunctionName
		}
		return records[i].FilePath < records[j].FilePath
	})

	if mode == model.ModeFunc {
		fmt.Fprintln(r.w, "file_path\tfunction_name\tadded\tmodified\tdeleted\tadded_code\tmodified_code\tdeleted_code")
		for _, rec := range records {
			m := rec.Metrics
			fmt.Fprintf(r.w, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", rec.FilePath, rec.FunctionName, m.Added, m.Modified, m.Deleted, m.AddedCode, m.ModifiedCode, m.DeletedCode)
		}
		return nil
	}

	fmt.Fprintln(r.w, "file_path\tadded\tmodified\tdeleted\tadded_code\tmodified_code\tdeleted_code")
	for _, rec := range records {
		m := rec.Metrics
		fmt.Fprintf(r.w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\n", rec.FilePath, m.Added, m.Modified, m.Deleted, m.AddedCode, m.ModifiedCode, m.DeletedCode)
	}
	return nil
}
