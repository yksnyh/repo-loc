package model

type CountMetrics struct {
	Total   int
	Blank   int
	Comment int
	Code    int
}

type DiffMetrics struct {
	Added        int
	Modified     int
	Deleted      int
	AddedCode    int
	ModifiedCode int
	DeletedCode  int
}
