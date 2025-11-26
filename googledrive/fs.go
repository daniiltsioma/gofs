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
	ListFiles(options ...ListOption) ([]*drive.File, error)
	Move(fileId string, toId string) error
}

type listConfig struct {
	parentId string
	mimeType string
}

type ListOption func(*listConfig)

func WithParent(id string) ListOption {
	return func(lc *listConfig) {
		lc.parentId = id
	}
}

func WithMimeType(mimeType string) ListOption {
	return func(lc *listConfig) {
		lc.mimeType = mimeType
	}
}

type DriveFS struct {
	srv DriveService
	root *DriveDir
}

func NewDriveFS(srv DriveService) *DriveFS {
	root := NewDriveDir(srv, "")
	root.Id = "root"
	return &DriveFS{
		srv: srv,
		root: root,
	}
}

// Root returns the root Drive directory of the file system.
func (fs *DriveFS) Root() *DriveDir {
	return fs.root
}