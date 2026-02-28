package git

import (
	"strings"

	"repoloc/internal/domain/ports"
	"repoloc/internal/util/execx"
)

type GitCLI struct{}

func NewGitCLI() *GitCLI { return &GitCLI{} }

var _ ports.GitPort = (*GitCLI)(nil)

func (g *GitCLI) IsRepo(root string) bool {
	res, err := execx.Run(root, "git", "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false
	}
	return strings.TrimSpace(res.Stdout) == "true"
}

func (g *GitCLI) CurrentBranch(root string) (string, error) {
	if !g.IsRepo(root) {
		return "", nil
	}
	res, err := execx.Run(root, "git", "branch", "--show-current")
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (g *GitCLI) HeadCommit(root string) (string, error) {
	if !g.IsRepo(root) {
		return "", nil
	}
	res, err := execx.Run(root, "git", "show", "-s", "--format=%H")
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (g *GitCLI) ResolveCommit(root, ref string) (string, error) {
	if !g.IsRepo(root) {
		return "", nil
	}
	res, err := execx.Run(root, "git", "rev-parse", ref)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (g *GitCLI) Diff(root, from, to string) ([]byte, error) {
	res, err := execx.Run(root, "git", "diff", "--no-color", from, to)
	if err != nil {
		// git diff returns exit code 1 when differences exist in some contexts; still use stdout.
		// We just return stdout regardless; treat command invocation errors separately.
	}
	return []byte(res.Stdout), nil
}
