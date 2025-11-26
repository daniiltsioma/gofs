package googledrive

import "testing"

func TestFile(t *testing.T) {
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