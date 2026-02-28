package ports

type FileEntry struct {
	RelPath string
	AbsPath string
}

type FileWalkPort interface {
	ListFiles(root string) ([]FileEntry, error)
}
