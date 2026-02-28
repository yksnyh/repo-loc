package main

import (
	"os"

	"repoloc/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
