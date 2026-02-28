package ports

type GitPort interface {
	IsRepo(root string) bool
	CurrentBranch(root string) (string, error) // repo外なら "" nil
	HeadCommit(root string) (string, error)    // repo外なら "" nil
	ResolveCommit(root, ref string) (string, error)
	Diff(root, from, to string) ([]byte, error)
}
