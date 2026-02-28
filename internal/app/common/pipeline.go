package common

import (
	"fmt"
	"os"
	"path/filepath"

	"repoloc/internal/domain/model"
)

func DirName(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return root
	}
	return filepath.Base(abs)
}

func ReadFile(absPath string) ([]byte, error) {
	b, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("read file: %s: %w", absPath, err)
	}
	return b, nil
}

func CalcCode(total, blank, comment int) int {
	code := total - blank - comment
	if code < 0 {
		return 0
	}
	return code
}

func DiffModified(added, deleted int) (modified, addedOnly, deletedOnly int) {
	if added < deleted {
		modified = added
	} else {
		modified = deleted
	}
	addedOnly = added - modified
	deletedOnly = deleted - modified
	return
}

func ApplyModifiedRule(added, deleted int, out *model.DiffMetrics, code bool) {
	mod, addOnly, delOnly := DiffModified(added, deleted)
	if code {
		out.ModifiedCode = mod
		out.AddedCode = addOnly
		out.DeletedCode = delOnly
	} else {
		out.Modified = mod
		out.Added = addOnly
		out.Deleted = delOnly
	}
}
