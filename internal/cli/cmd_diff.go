package cli

import (
	"flag"
	"fmt"

	"repoloc/internal/app/diff"
	"repoloc/internal/domain/model"
	"repoloc/internal/infra/analyze"
	"repoloc/internal/infra/detect"
	"repoloc/internal/infra/git"
	csvrep "repoloc/internal/infra/report/csv"
	stdoutrep "repoloc/internal/infra/report/stdout"
)

func runDiff(args []string) int {
	fsFlag := flag.NewFlagSet("diff", flag.ContinueOnError)
	fsFlag.SetOutput(stderr())

	from := fsFlag.String("from", "", "before ref (commit/branch/tag)")
	to := fsFlag.String("to", "", "after ref (commit/branch/tag)")
	rootPtr, modePtr, outPtr, recordsOnlyPtr := bindCommon(fsFlag)

	if err := fsFlag.Parse(args); err != nil {
		return 2
	}

	common := CommonFlags{
		Root:        *rootPtr,
		Mode:        model.Mode(*modePtr),
		Out:         *outPtr,
		RecordsOnly: *recordsOnlyPtr,
	}
	if err := common.Validate(); err != nil {
		fmt.Fprintln(stderr(), err)
		return 2
	}
	if *from == "" || *to == "" {
		fmt.Fprintln(stderr(), "--from and --to are required")
		return 2
	}

	// wiring
	g := git.NewGitCLI()
	det := detect.NewByExtDetector()
	reg := analyze.NewRegistry()

	var reporter model.Reporter
	if common.Out != "" {
		reporter = csvrep.New(common.Out, common.RecordsOnly)
	} else {
		reporter = stdoutrep.New(common.RecordsOnly)
	}

	svc := diff.NewService(diff.Deps{
		Git:       g,
		Detector:  det,
		Analyzers: reg,
		Reporter:  reporter,
	})

	if err := svc.Run(diff.Input{
		Root: common.Root,
		From: *from,
		To:   *to,
		Mode: common.Mode,
	}); err != nil {
		fmt.Fprintln(stderr(), "ERROR:", err)
		return 1
	}

	return 0
}
