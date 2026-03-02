package cli

import (
	"errors"
	"flag"
	"fmt"

	"repoloc/internal/domain/model"
)

type CommonFlags struct {
	Root        string
	Mode        model.Mode
	Out         string
	RecordsOnly bool
}

func parseCommon(fs *flag.FlagSet) *CommonFlags {
	root := fs.String("root", ".", "repository root path")
	mode := fs.String("mode", "file", "count mode: file|func")
	out := fs.String("out", "", "output file path (csv). if empty, prints to stdout")
	recordsOnly := fs.Bool("records-only", false, "write records only without meta information")
	return &CommonFlags{
		Root:        *root,
		Mode:        model.Mode(*mode),
		Out:         *out,
		RecordsOnly: *recordsOnly,
	}
}

func bindCommon(fs *flag.FlagSet) (root *string, mode *string, out *string, recordsOnly *bool) {
	root = fs.String("root", ".", "repository root path")
	mode = fs.String("mode", "file", "count mode: file|func")
	out = fs.String("out", "", "output file path (csv). if empty, prints to stdout")
	recordsOnly = fs.Bool("records-only", false, "write records only without meta information")
	return
}

func (f *CommonFlags) Validate() error {
	if f.Root == "" {
		return errors.New("root is required")
	}
	if f.Mode != model.ModeFile && f.Mode != model.ModeFunc {
		return fmt.Errorf("invalid mode: %s (expected file|func)", f.Mode)
	}
	return nil
}
