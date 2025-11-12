package googledrive

import "google.golang.org/api/drive/v3"

type DriveService interface {
	CreateFile(*drive.File) (*drive.File, error)
}

type DriveFS struct {
	srv DriveService
}