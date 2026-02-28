package fs

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// IgnoreMatcher is a minimal .gitignore-like matcher.
// This is intentionally simplistic: supports
// - blank lines / comments (#)
// - suffix patterns like "*.log"
// - directory prefix "dir/" (matches any under that dir)
// - exact file path match
type IgnoreMatcher struct {
	root     string
	patterns []string
}

func LoadIgnore(root string) (*IgnoreMatcher, error) {
	p := filepath.Join(root, ".gitignore")
	f, err := os.Open(p)
	if err != nil {
		// no .gitignore is OK
		return &IgnoreMatcher{root: root, patterns: nil}, nil
	}
	defer f.Close()

	var pats []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		pats = append(pats, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return &IgnoreMatcher{root: root, patterns: pats}, nil
}

func (m *IgnoreMatcher) Match(relPath string, isDir bool) bool {
	rel := filepath.ToSlash(relPath)

	// Always ignore .git
	if rel == ".git" || strings.HasPrefix(rel, ".git/") {
		return true
	}

	for _, pat := range m.patterns {
		p := filepath.ToSlash(strings.TrimSpace(pat))
		if p == "" {
			continue
		}

		// dir prefix: "foo/"
		if strings.HasSuffix(p, "/") {
			if rel == strings.TrimSuffix(p, "/") || strings.HasPrefix(rel, p) {
				return true
			}
			continue
		}

		// suffix glob: "*.log"
		if strings.HasPrefix(p, "*.") {
			suffix := strings.TrimPrefix(p, "*")
			if strings.HasSuffix(rel, suffix) {
				return true
			}
			continue
		}

		// exact match
		if rel == p {
			return true
		}
	}

	return false
}
