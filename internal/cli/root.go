package cli

import (
	"fmt"
)

func Run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 2
	}

	switch args[0] {
	case "count":
		return runCount(args[1:])
	case "diff":
		return runDiff(args[1:])
	case "-h", "--help", "help":
		printUsage()
		return 0
	default:
		fmt.Fprintf(stderr(), "unknown command: %s\n", args[0])
		printUsage()
		return 2
	}
}

func printUsage() {
	fmt.Fprintln(stdout(), "Usage:")
	fmt.Fprintln(stdout(), "  repoloc count [--root <path>] [--mode file|func] [--out <path>] [--records-only]")
	fmt.Fprintln(stdout(), "  repoloc diff  --from <ref> --to <ref> [--root <path>] [--mode file|func] [--out <path>] [--records-only]")
	fmt.Fprintln(stdout(), "")
	fmt.Fprintln(stdout(), "Examples:")
	fmt.Fprintln(stdout(), "  repoloc count --root . --mode file")
	fmt.Fprintln(stdout(), "  repoloc count --out out.csv")
	fmt.Fprintln(stdout(), "  repoloc count --records-only")
	fmt.Fprintln(stdout(), "  repoloc diff --from HEAD~1 --to HEAD --mode file")
}
