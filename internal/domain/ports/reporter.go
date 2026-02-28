package ports

import "repoloc/internal/domain/model"

type ReporterPort interface {
	WriteCount(meta model.CountMeta, mode model.Mode, records []model.CountRecord) error
	WriteDiff(meta model.DiffMeta, mode model.Mode, records []model.DiffRecord) error
}
