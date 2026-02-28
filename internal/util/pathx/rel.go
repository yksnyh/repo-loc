package pathx

import (
	"path/filepath"
)

func Rel(root, abs string) (string, error) {
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", err
	}
	// Normalize to slash for outputs if desired; for now keep OS separators.
	return rel, nil
}
