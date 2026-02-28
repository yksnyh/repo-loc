package cli

import (
	"flag"
	"fmt"

	"repoloc/internal/app/count"
	"repoloc/internal/domain/model"
	"repoloc/internal/infra/analyze"
	"repoloc/internal/infra/detect"
	"repoloc/internal/infra/fs"
	"repoloc/internal/infra/git"
	csvrep "repoloc/internal/infra/report/csv"
	stdoutrep "repoloc/internal/infra/report/stdout"
)

func runCount(args []string) int {
	fsFlag := flag.NewFlagSet("count", flag.ContinueOnError)
	fsFlag.SetOutput(stderr())

	rootPtr, modePtr, outPtr := bindCommon(fsFlag)
	if err := fsFlag.Parse(args); err != nil {
		return 2
	}

	common := CommonFlags{
		Root: *rootPtr,
		Mode: model.Mode(*modePtr),
		Out:  *outPtr,
	}
	if err := common.Validate(); err != nil {
		fmt.Fprintln(stderr(), err)
		return 2
	}

	// wiring
	g := git.NewGitCLI()
	w := fs.NewWalker()
	det := detect.NewByExtDetector()
	reg := analyze.NewRegistry()

	var reporter model.Reporter
	if common.Out != "" {
		reporter = csvrep.New(common.Out)
	} else {
		reporter = stdoutrep.New()
	}

	svc := count.NewService(count.Deps{
		Git:      g,
		Walker:   w,
		Detector: det,
		Analyzers: reg,
		Reporter: reporter,
	})

	if err := svc.Run(count.Input{
		Root: common.Root,
		Mode: common.Mode,
	}); err != nil {
		fmt.Fprintln(stderr(), "ERROR:", err)
		return 1
	}

	return 0
}
