package backups

type Folder struct {
	location string
	paths    []string
}

func NewFolder(location string, paths ...string) Folder {
	return Folder{location: location, paths: paths}
}
