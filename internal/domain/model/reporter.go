package model

type Reporter interface {
	WriteCount(meta CountMeta, mode Mode, records []CountRecord) error
	WriteDiff(meta DiffMeta, mode Mode, records []DiffRecord) error
}
