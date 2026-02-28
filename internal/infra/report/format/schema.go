package format

import "repoloc/internal/domain/model"

func CountHeader(mode model.Mode) []string {
	if mode == model.ModeFunc {
		return []string{"file_path", "function_name", "total", "blank", "comment", "code"}
	}
	return []string{"file_path", "total", "blank", "comment", "code"}
}

func DiffHeader(mode model.Mode) []string {
	if mode == model.ModeFunc {
		return []string{"file_path", "function_name", "added", "modified", "deleted", "added_code", "modified_code", "deleted_code"}
	}
	return []string{"file_path", "added", "modified", "deleted", "added_code", "modified_code", "deleted_code"}
}
