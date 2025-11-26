package googledrive

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"google.golang.org/api/drive/v3"
)

type StubDriveService struct {
	files  map[string]*drive.File
}

func NewStubDriveService() *StubDriveService {
	return &StubDriveService{
		files: map[string]*drive.File{},
	}
}

func (srv *StubDriveService) generateId() string {
	length := 20
	chars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	s := make([]rune, length)
	for i := range s {
		s[i] = chars[rand.IntN(len(chars))]
	}
	return string(s)
}

func (srv *StubDriveService) CreateFile(file *drive.File) (*drive.File, error) {
	id := srv.generateId()
	for {
		if _, ok := srv.files[id]; ok {
			id = srv.generateId()
		} else {
			break
		}
	}
	srv.files[id] = file
	file.Id = id
	return file, nil
}

func (srv *StubDriveService) DeleteFile(fileId string) error {
	if _, ok := srv.files[fileId]; !ok {
		return fmt.Errorf("file %s does not exist", fileId)
	}
	delete(srv.files, fileId)
	return nil
}

func (srv *StubDriveService) ListFiles(options ...ListOption) (files []*drive.File, err error) {
	config := listConfig{}
	for _, opt := range options {
		opt(&config)
	}
	
	for _, v := range srv.files {
		// sort by parent
		if config.parentId != "" && (len(v.Parents) == 0 || v.Parents[0] != config.parentId) {
			continue
		}

		// sort by mime type
		if config.mimeType != "" && v.MimeType != config.mimeType {
			continue
		}

		files = append(files, v)
	}
	return
}

func (srv *StubDriveService) Move(fileId string, toId string) error {
	file, ok := srv.files[fileId]
	if !ok {
		return fmt.Errorf("file with id %s not found on server", fileId)
	}

	to, ok := srv.files[toId]
	if !ok {
		return fmt.Errorf("destination with id %s not found on server", to.Id)
	}

	if to.MimeType != folderMimeType {
		return fmt.Errorf("file %s is not a folder", to.Id)
	}

	file.Parents = []string{toId}
	return nil
}

func initFS() (srv *StubDriveService, fs *DriveFS, root *DriveDir) {
	srv = NewStubDriveService()
	fs = NewDriveFS(srv)
	root = fs.Root()
	return
}

func mustCreateDir(t *testing.T, parent *DriveDir, name string) *DriveDir {
	t.Helper()

	dir, err := parent.CreateDir(name)
	if err != nil {
		t.Fatalf("error creating directory %s: %v", name, err)
	}
	return dir
}

func mustCreateFile(t *testing.T, parent *DriveDir, name string) *DriveFile {
	t.Helper()
	
	file, err := parent.CreateFile(name)
	if err != nil {
		t.Fatalf("error creating file %s: %v", name, err)
	}
	return file
}

func assertEqual[T comparable](t *testing.T, got, want T, errMsg string) {
	if got != want {
		t.Fatalf("%s, got %v, want %v", errMsg, got, want)
	}
}

func assertNoError(t *testing.T, got error) {
	t.Helper()
	if got != nil {
		t.Errorf("expected no error but got %v", got)
	}
}

func assertError(t *testing.T, got error) {
	t.Helper()
	if got == nil {
		t.Fatalf("expected an error but got none")
	}
}

func assertContainsDriveDir(t *testing.T, parent, child *DriveDir) {
	t.Helper()
	driveDir, ok := parent.dirs[child.name]; 
	if !ok {
		t.Fatalf("expected %s/ to contain %s/", parent.name, child.name)
	}
	if driveDir.Id != child.Id {
		t.Fatalf("expected %s/ to contain %s/ with id %s, instead got id %s", parent.name, child.name, child.Id, driveDir.Id)
	}
}

func assertNotContainsDriveDir(t *testing.T, parent, child *DriveDir) {
	t.Helper()
	if driveDir, ok := parent.dirs[child.name]; ok {
		if driveDir.Id == child.Id {
			t.Fatalf("did not expect %s/ to contain %s/ with id %s", parent.name, child.name, child.Id)
		}
	}
}

func assertContainsDriveFile(t *testing.T, parent *DriveDir, child *DriveFile) {
	t.Helper()
	driveFile, ok := parent.files[child.name]; 
	if !ok {
		t.Fatalf("expected %s/ to contain %s", parent.name, child.name)
	}
	if driveFile.id != child.id {
		t.Fatalf("expected %s/ to contain %s with id %s, instead got id %s", parent.name, child.name, child.id, driveFile.id)
	}
}

func assertNotContainsDriveFile(t *testing.T, parent *DriveDir, child *DriveFile) {
	t.Helper()
	if driveFile, ok := parent.files[child.name]; ok {
		if driveFile.id == child.id {
			t.Fatalf("did not expect %s/ to contain %s with id %s", parent.name, child.name, child.id)
		}
	}
}

func assertServerFilesCount(t *testing.T, srv *StubDriveService, count int) {
	t.Helper()
	if len(srv.files) != count {
		t.Fatalf("expected the server to have %d files, got %d", count, len(srv.files))
	}
}

func assertDriveDirParent(t *testing.T, child, parent *DriveDir) {
	t.Helper()
	if child.parent != parent {
		t.Fatalf("expected parent of %s/ to be %s/, got %s/", child.name, parent.name, child.parent.name)
	}
}

func assertDriveFileParent(t *testing.T, child *DriveFile, parent *DriveDir) {
	t.Helper()
	if child.parent != parent {
		t.Fatalf("expected %s's parent to be %s/, got %s/", child.name, parent.name, child.parent.name)
	}
}

func assertServerParent(t *testing.T, srv *StubDriveService, fileId, parentId string) {
	t.Helper()
	parents := srv.files[fileId].Parents

	serverFileName := srv.files[fileId].Name
	serverExpectedParentName := srv.files[parentId].Name

	if len(parents) == 0 {
		t.Fatalf("server: expected %s's parents to be %s/, got none", serverFileName, serverExpectedParentName)
	} else if parents[0] != parentId {
		serverActualParentName := srv.files[parents[0]].Name
		t.Fatalf("server: expected %s's parents to be %s/, got %s/", serverFileName, serverExpectedParentName, serverActualParentName)
	}
}

func assertServerFileExists(t *testing.T, srv *StubDriveService, fileId string) {
	t.Helper()
	if _, ok := srv.files[fileId]; !ok {
		t.Fatalf("server: file %s does not exist", fileId)
	}
}