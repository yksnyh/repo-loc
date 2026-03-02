package git

import (
	"os"
	"path/filepath"
	"strings"

	"repoloc/internal/domain/ports"
	"repoloc/internal/util/execx"
)

type GitCLI struct{}

func NewGitCLI() *GitCLI { return &GitCLI{} }

var _ ports.GitPort = (*GitCLI)(nil)

func (g *GitCLI) IsRepo(root string) bool {
	res, err := execx.Run(g.workDir(root), "git", "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return false
	}
	return strings.TrimSpace(res.Stdout) == "true"
}

func (g *GitCLI) CurrentBranch(root string) (string, error) {
	if !g.IsRepo(root) {
		return "", nil
	}
	res, err := execx.Run(g.workDir(root), "git", "branch", "--show-current")
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (g *GitCLI) HeadCommit(root string) (string, error) {
	if !g.IsRepo(root) {
		return "", nil
	}
	res, err := execx.Run(g.workDir(root), "git", "show", "-s", "--format=%H")
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (g *GitCLI) ResolveCommit(root, ref string) (string, error) {
	if !g.IsRepo(root) {
		return "", nil
	}
	res, err := execx.Run(g.workDir(root), "git", "rev-parse", ref)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (g *GitCLI) Diff(root, from, to string) ([]byte, error) {
	args := []string{"diff", "--no-color", from, to}
	if pathspec := g.pathspec(root); pathspec != "" {
		args = append(args, "--", pathspec)
	}

	res, err := execx.Run(g.workDir(root), "git", args...)
	if err != nil {
		// git diff returns exit code 1 when differences exist in some contexts; still use stdout.
		// We just return stdout regardless; treat command invocation errors separately.
	}
	return []byte(res.Stdout), nil
}

func (g *GitCLI) workDir(root string) string {
	info, err := os.Stat(root)
	if err != nil {
		return root
	}
	if info.IsDir() {
		return root
	}
	return filepath.Dir(root)
}

func (g *GitCLI) pathspec(root string) string {
	info, err := os.Stat(root)
	if err != nil || info.IsDir() {
		return ""
	}
	return filepath.Base(root)
}
