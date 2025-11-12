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
		_, _, root := initFS()
		
		got := root.Path()
		want := "/"
		assertEqual(t, got, want, "wrong root path")
	})

	t.Run("creates new directory in root", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		folder, err := root.CreateDir(folderName)
		assertNoError(t, err)

		// check that root contains the folder
		assertContainsDriveDir(t, root, folder)

		// check the root is parent of folder
		assertDriveDirParent(t, folder, root)

		// check that file exists on server 
		driveFolder, ok := srv.files[folder.Id]
		if !ok {
			t.Errorf("expected file to be created on drive")
		}

		// validate server file
		assertEqual(t, driveFolder.Name, folder.name, "wrong folder name")
		assertEqual(t, driveFolder.MimeType, folderMimeType, "wrong MIME type")
	})

	t.Run("returns path of nested directory", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		folder, err := root.CreateDir(folderName)
		assertNoError(t, err)

		got := folder.Path()
		want := "/folder/"

		assertEqual(t, got, want, "wrong path")
	})

	t.Run("does not create a duplicate directory", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		folder, err := root.CreateDir(folderName)
		folderId := folder.Id
		assertNoError(t, err)

		_, err = root.CreateDir(folderName)
		assertError(t, err)

		// check server files count
		assertServerFilesCount(t, srv, 1)

		// check that folder still exists on server
		assertServerFileExists(t, srv, folderId)
	})

	t.Run("gets the child directory", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		folder := mustCreateDir(t, root, folderName)

		dir, err := root.GetDirectory(folderName)
		assertNoError(t, err)
		assertEqual(t, dir.Id, folder.Id, "wrong folder id")

		// check that pointers are the same
		assertEqual(t, dir, folder, "wrong pointer")
	})

	t.Run("returns error when getting a non-existent folder", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"

		_, err := root.GetDirectory(folderName)
		assertError(t, err)
	})

	t.Run("deletes the folder with all contents", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		nestedFolderName := "nested"

		folder := mustCreateDir(t, root, folderName)
		_ = mustCreateDir(t, folder, nestedFolderName)

		err := folder.Delete()
		assertNoError(t, err)
		assertEqual(t, len(root.dirs), 0, "wrong number of dirs in root")
		assertEqual(t, len(srv.files), 0, "wrong number of files on server")
	})

	t.Run("creates a file", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		file := mustCreateFile(t, folder, fileName)

		assertDriveFileParent(t, file, folder)
		assertContainsDriveFile(t, folder, file)
		assertServerFilesCount(t, srv, 2)
		assertServerFileExists(t, srv, file.id)
		assertServerParent(t, srv, file.id, folder.Id)
	})

	t.Run("does not create a duplicate file", func(t *testing.T) {
		srv, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		_ = mustCreateFile(t, folder, fileName)
		_, err := folder.CreateFile(fileName)

		assertError(t, err)
		assertEqual(t, len(folder.files), 1, "wrong number of files in folder/")
		assertServerFilesCount(t, srv, 2)
	})

	t.Run("finds a file in the folder", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		file := mustCreateFile(t, folder, fileName)
		foundFile, err := folder.GetFile(fileName)
		assertNoError(t, err)

		assertEqual(t, foundFile.name, file.name, "wrong file name")
		assertEqual(t, foundFile.id, file.id, "wrong file id")
	})

	t.Run("does not find a non-existent file", func(t *testing.T) {
		_, _, root := initFS()

		folderName := "folder"
		fileName := "foo.txt"

		folder := mustCreateDir(t, root, folderName)
		_, err := folder.GetFile(fileName)
		assertError(t, err)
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
		assertError(t, err)
		assertServerFilesCount(t, srv, 1)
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

		// check that it is gone from source DriveDir
		assertNotContainsDriveDir(t, first, nested)

		// check that it is found in destination DriveDir
		assertContainsDriveDir(t, second, nested)
		// check that Id is the same
		dir, err := second.GetDirectory(nestedFolderName)
		assertNoError(t, err)
		assertEqual(t, dir.Id, nested.Id, "wrong folder id")

		// check that server has the correct number of files
		assertServerFilesCount(t, srv, 3)

		// check DriveDir parent 
		assertDriveDirParent(t, dir, second)

		// check server item got parents
		assertServerParent(t, srv, dir.Id, second.Id)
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
		assertError(t, err)

		// check that is still in the source directory
		assertContainsDriveDir(t, first, firstNested)
		// check that Id is the same
		firstFound, err := first.GetDirectory(nestedFolderName)
		assertNoError(t, err)
		assertEqual(t, firstFound.Id, firstNested.Id, "wrong folder id for firstNested")

		// check that it is not in destination directory
		assertNotContainsDriveDir(t, second, firstNested)
		// check that Id is the same
		secondFound, err := second.GetDirectory(nestedFolderName)
		assertNoError(t, err)
		assertEqual(t, secondFound.Id, secondNested.Id, "wrong folder id for secondNested")

		// check the number of items on the server
		assertServerFilesCount(t, srv, 4)
	})

	t.Run("moves the file", func(t *testing.T) {
		srv, _, root := initFS()

		firstFolderName := "first"
		secondFolderName := "second"
		fileName := "foo.txt"
		
		first := mustCreateDir(t, root, firstFolderName)
		second := mustCreateDir(t, root, secondFolderName)
		file := mustCreateFile(t, first, fileName)

		err := file.Move(second)
		assertNoError(t, err)

		// check that it is gone from source DriveDir
		assertNotContainsDriveFile(t, first, file)

		// check that it is found in destination DriveDir
		assertContainsDriveFile(t, second, file)

		// check that server has the correct number of files
		assertServerFilesCount(t, srv, 3)

		// check DriveFile parent 
		assertDriveFileParent(t, file, second)

		// check server parent
		assertServerParent(t, srv, file.id, second.Id)
	})

	t.Run("does not move the file if duplicate exists in the destination", func(t *testing.T) {
		srv, _, root := initFS()

		firstFolderName := "first"
		secondFolderName := "second"
		fileName := "foo.txt"
		
		first := mustCreateDir(t, root, firstFolderName)
		second := mustCreateDir(t, root, secondFolderName)
		firstFile := mustCreateFile(t, first, fileName)
		secondFile := mustCreateFile(t, second, fileName)

		err := firstFile.Move(second)
		if err == nil {
			t.Errorf("expected error but got none")
		}

		// check that it is still in the source directory
		assertContainsDriveFile(t, first, firstFile)

		// check that it is not in the destination directory
		assertNotContainsDriveFile(t, second, firstFile)

		// check that the original second file is still in the destination directory
		assertContainsDriveFile(t, second, secondFile)

		// assert the server files count
		assertServerFilesCount(t, srv, 4)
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