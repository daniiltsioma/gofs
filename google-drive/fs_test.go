package googledrive

import (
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


func TestDriveFS(t *testing.T) {
	t.Run("return root path", func(t *testing.T) {
		srv := NewStubDriveService()
		fs := NewDriveFS(srv)
		root := fs.Root()
		
		got := root.Path()
		want := "/"
		assertEqual(t, got, want)
	})

	t.Run("creates new directory in root", func(t *testing.T) {
		srv := NewStubDriveService()
		fs := NewDriveFS(srv)
		root := fs.Root()

		folderName := "folder"
		folder, err := root.CreateDir(folderName)
		assertNoError(t, err)
		
		if folder.parent != root {
			t.Errorf("%s/ is not parent of the %s/", root.name, folder.name)
		}
		if _, ok := root.dirs[folder.name]; !ok {
			t.Errorf("%s/ is not a child of %s/", folder.name, root.name)
		}

		driveFolder, ok := srv.files[folder.Id]
		if !ok {
			t.Errorf("expected file to be created on drive")
		}
		if driveFolder.Name != folder.name {
			t.Errorf("wrong folder name, got %s want %s", driveFolder.Name, folder.name)
		}
		if driveFolder.MimeType != folderMimeType {
			t.Errorf("wrong MIME type, got %s want %s", driveFolder.MimeType, folderMimeType)
		}
	})

	t.Run("returns path of nested directory", func(t *testing.T) {
		srv := NewStubDriveService()
		fs := NewDriveFS(srv)
		root := fs.Root()

		folderName := "folder"
		folder, err := root.CreateDir(folderName)
		assertNoError(t, err)

		got := folder.Path()
		want := "/folder/"

		assertEqual(t, got, want)
	})

	t.Run("does not create a duplicate directory", func(t *testing.T) {
		srv := NewStubDriveService()
		fs := NewDriveFS(srv)
		root := fs.Root()

		folderName := "folder"
		folder, err := root.CreateDir(folderName)
		folderId := folder.Id
		assertNoError(t, err)

		_, err = root.CreateDir(folderName)
		if err == nil {
			t.Errorf("expected error but got none")
		}

		if len(srv.files) > 1 {
			t.Errorf("expected server to have 1 file but got %d", len(srv.files))
		}
		for id := range srv.files {
			if id != folderId {
				t.Errorf("unexpected id overwrite")
			}
			break
		}
	})
}

func assertEqual(t *testing.T, got, want string) {
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}
}

func assertNoError(t *testing.T, got error) {
	t.Helper()
	if got != nil {
		t.Errorf("expected no error but got %v", got)
	}
}