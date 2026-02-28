package model

type CountMeta struct {
	DirectoryName string
	Branch        string
	CommitID      string
}

type DiffMeta struct {
	DirectoryName   string
	BeforeBranch    string
	BeforeCommitID  string
	AfterBranch     string
	AfterCommitID   string
}
