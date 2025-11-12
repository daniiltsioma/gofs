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

	t.Run("gets the child directory", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		folder := mustCreateDir(t, root, folderName)

		dir, err := root.GetDirectory(folderName)
		if err != nil {
			t.Fatalf("expected no error but got %v", err)
		}
		if dir.Id != folder.Id {
			t.Errorf("expected id %s, got %s", folder.Id, dir.Id)
		}
		if dir != folder {
			t.Errorf("expected pointers to the same folder")
		}
	})

	t.Run("returns error when getting a non-existent folder", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"

		_, err := root.GetDirectory(folderName)
		if err == nil {
			t.Fatal("expected error but got none")
		}
	})

	t.Run("deletes the folder with all contents", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		nestedFolderName := "nested"

		folder := mustCreateDir(t, root, folderName)
		_ = mustCreateDir(t, folder, nestedFolderName)

		err := folder.Delete()
		if err != nil {
			t.Errorf("expected no error but got %v", err)
		}
		if len(root.dirs) != 0 {
			t.Errorf("expected root to have 0 dirs, got %d", len(root.dirs))
		}
		if len(srv.files) != 0 {
			t.Errorf("expected to have 0 files, got %d", len(srv.files))
		}
	})

	t.Run("creates a file", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		file, err := folder.CreateFile(fileName)
		assertNoError(t, err)

		if file.parent != folder {
			t.Errorf("%s/ is not the parent of %s", folder.name, file.name)
		}
		if _, ok := folder.files[file.name]; !ok {
			t.Errorf("%s is not a child of %s/", file.name, folder.name)
		}
		if len(srv.files) != 2 {
			t.Errorf("expected to have 2 files on server, got %d", len(srv.files))
		}
		driveFile, ok := srv.files[file.id]
		if !ok {
			t.Errorf("file not found on server")
		}
		if len(driveFile.Parents) == 0 {
			t.Fatalf("drive file got no parents")
		}
		if driveFile.Parents[0] != folder.Id {
			t.Errorf("wrong parent of drive file, got %s want %s", driveFile.Parents[0], folder.Id)
		}
	})

	t.Run("does not create a duplicate file", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		_ = mustCreateFile(t, folder, fileName)
		_, err := folder.CreateFile(fileName)

		if err == nil {
			t.Errorf("expected error but got none")
		}
		if len(folder.files) != 1 {
			t.Errorf("expected folder to have 1 file, got %d", len(folder.files))
		}
		if len(srv.files) != 2 {
			t.Errorf("expected server to have 2 files, got %d", len(srv.files))
		}
	})

	t.Run("finds a file in the folder", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		file := mustCreateFile(t, folder, fileName)
		foundFile, err := folder.GetFile(fileName)
		if err != nil {
			t.Errorf("expected to find file")
		}
		if foundFile.name != file.name {
			t.Errorf("wrong file name, expected %s but got %s", file.name, foundFile.name)
		}
		if foundFile.id != file.id {
			t.Errorf("wrong file id, expected %s but got %s", file.id, foundFile.id)
		}
	})

	t.Run("does not find a non-existent file", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		_, err := folder.GetFile(fileName)
		if err == nil {
			t.Errorf("expected an error but got none")
		}
	})

	t.Run("deletes a file", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		file := mustCreateFile(t, folder, fileName)

		err := file.Delete()
		assertNoError(t, err)
		_, err = folder.GetFile(fileName)
		if err == nil {
			t.Errorf("%s not removed from %s/", fileName, folder.name)
		}
		if len(srv.files) != 1 {
			t.Errorf("expected server to have 1 file but got %d", len(srv.files))
		}
	})

	t.Run("moves a folder", func(t *testing.T) {
		srv, _, root := initFS()

		firstFolderName := "first"
		secondFolderName := "second"
		nestedFolderName := "nested"
		
		first := mustCreateDir(t, root, firstFolderName)
		second := mustCreateDir(t, root, secondFolderName)
		nested := mustCreateDir(t, first, nestedFolderName)

		err := nested.Move(second)
		assertNoError(t, err)

		_, err = first.GetDirectory(nestedFolderName)
		if err == nil {
			t.Errorf("did not expect to find %s/ inside %s/", nestedFolderName, firstFolderName)
		}
		dir, err := second.GetDirectory(nestedFolderName)	
		assertNoError(t, err)
		if dir.Id != nested.Id {
			t.Errorf("expected id %s but got %s", nested.Id, dir.Id)
		}

		if len(srv.files) != 3 {
			t.Errorf("expected server to have 3 files but got %d", len(srv.files))
		}

		if dir.parent != second {
			t.Errorf("expected %s/ to be parent of %s/, but got %s/", second.name, dir.name, dir.parent.name)
		}

		if len(srv.files[dir.Id].Parents) == 0 {
			t.Fatalf("%s/ has no parents on server", dir.name)
		}
	
		parentId := srv.files[dir.Id].Parents[0] 
		if parentId != second.Id {
			t.Errorf("server: expected %s/ to be parent of %s/ but got %s/", second.name, dir.name, srv.files[parentId].Name)	
		}
	})

	t.Run("does not move the folder if duplicate exists in the destination", func(t *testing.T) {
		srv, _, root := initFS()

		firstFolderName := "first"
		secondFolderName := "second"
		nestedFolderName := "nested"
		
		first := mustCreateDir(t, root, firstFolderName)
		second := mustCreateDir(t, root, secondFolderName)
		firstNested := mustCreateDir(t, first, nestedFolderName)
		secondNested := mustCreateDir(t, second, nestedFolderName)

		err := firstNested.Move(second)
		if err == nil {
			t.Errorf("expected the error but got none")
		}

		firstFound, err := first.GetDirectory(nestedFolderName)
		assertNoError(t, err)
		if firstNested.Id != firstFound.Id {
			t.Errorf("expected to find id %s but found %s", firstNested.Id, firstFound.Id)
		}
		secondFound, err := second.GetDirectory(nestedFolderName)
		assertNoError(t, err)
		if secondNested.Id != secondFound.Id {
			t.Errorf("expected to find id %s but found %s", secondNested.Id, secondFound.Id)
		}

		if len(srv.files) != 4 {
			t.Errorf("expected server to have 4 files but got %d", len(srv.files))
		}
	})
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

func assertEqual(t *testing.T, got, want string) {
	t.Helper()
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