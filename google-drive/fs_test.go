package googledrive

import (
	"testing"

	"google.golang.org/api/drive/v3"
)

const (
	folderMimeType = "application/vnd.google-apps.folder"
	textMimeType   = "text/plain"
)

type StubDriveService struct {
	dirs  map[string]*drive.File
	files  map[string]*drive.File
}

func (srv *StubDriveService) CreateFile(file *drive.File) (*drive.File, error) {
	switch file.MimeType {
	case folderMimeType:
		srv.dirs[file.Name] = file
	default:
		srv.files[file.Name] = file
	}
	return file, nil
}

func NewStubDriveService() *StubDriveService {
	return &StubDriveService{
		dirs: map[string]*drive.File{},
		files: map[string]*drive.File{},
	}
}

func TestDriveFS(t *testing.T) {
	t.Run("creates a folder", func(t *testing.T) {
		stubService := NewStubDriveService()
		fs := DriveFS{stubService}

		folderName := "folder"

		file := &drive.File{
			Name: folderName,
			MimeType: folderMimeType,
		}
		_, err := fs.srv.CreateFile(file)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if _, ok := stubService.dirs[folderName]; !ok {
			t.Errorf("did not create the folder")
		}
	})

	t.Run("creates a file", func(t *testing.T) {
		stubService := NewStubDriveService()
		fs := DriveFS{stubService}

		fileName := "file.txt"

		file := &drive.File{
			Name: fileName,
			MimeType: textMimeType,
		}

		_, err := fs.srv.CreateFile(file)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if _, ok := stubService.files[fileName]; !ok {
			t.Errorf("did not create the file")
		}
	})
}