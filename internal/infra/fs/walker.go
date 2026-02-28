package fs

import (
	"os"
	"path/filepath"

	"repoloc/internal/domain/ports"
	"repoloc/internal/util/pathx"
)

type Walker struct{}

func NewWalker() *Walker { return &Walker{} }

func (w *Walker) ListFiles(root string) ([]ports.FileEntry, error) {
	ig, err := LoadIgnore(root)
	if err != nil {
		return nil, err
	}

	var out []ports.FileEntry
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}

		rel, err := pathx.Rel(root, path)
		if err != nil {
			return err
		}

		// ignore dirs early
		if d.IsDir() {
			if ig.Match(rel, true) {
				return filepath.SkipDir
			}
			return nil
		}

		// ignore file
		if ig.Match(rel, false) {
			return nil
		}

		// quick binary check (read small chunk)
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		buf := make([]byte, 4096)
		n, _ := f.Read(buf)
		if n > 0 && IsBinary(buf[:n]) {
			return nil
		}

		out = append(out, ports.FileEntry{
			RelPath: rel,
			AbsPath: path,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
