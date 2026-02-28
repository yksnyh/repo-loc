package model

type CountRecord struct {
	FilePath     string
	FunctionName string
	Metrics      CountMetrics
}

type DiffRecord struct {
	FilePath     string
	FunctionName string
	Metrics      DiffMetrics
}
