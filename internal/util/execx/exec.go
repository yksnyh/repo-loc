package execx

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

type Result struct {
	Stdout string
	Stderr string
	Code   int
}

func Run(dir string, name string, args ...string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir

	var outb, errb bytes.Buffer
	cmd.Stdout = &outb
	cmd.Stderr = &errb

	err := cmd.Run()

	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
		}
	}

	return Result{
		Stdout: outb.String(),
		Stderr: errb.String(),
		Code:   code,
	}, err
}
