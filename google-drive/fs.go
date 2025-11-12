package googledrive

import (
	"google.golang.org/api/drive/v3"
)

const (
	folderMimeType = "application/vnd.google-apps.folder"
	textMimeType   = "text/plain"
)

type DriveService interface {
	CreateFile(*drive.File) (*drive.File, error)
	DeleteFile(fileId string) error
	Move(fileId string, toId string) error
}

type DriveFS struct {
	srv DriveService
	root *DriveDir
}

func NewDriveFS(srv DriveService) *DriveFS {
	return &DriveFS{
		srv: srv,
		root: NewDriveDir(srv, ""),
	}
}

// Root returns the root Drive directory of the file system.
func (fs *DriveFS) Root() *DriveDir {
	return fs.root
}