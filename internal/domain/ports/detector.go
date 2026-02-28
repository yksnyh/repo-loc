package ports

import "repoloc/internal/domain/model"

type DetectorPort interface {
	Detect(path string) model.Language
}
