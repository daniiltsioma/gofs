package googledrive

import "testing"

func TestDir(t *testing.T) {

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

	t.Run("list root directories", func(t *testing.T) {
		_, _, root := initFS()

		firstFolderName := "first"
		firstNestedFolderName := "foo"
		secondNestedFolderName := "bar"

		filename := "file.txt"

		first := mustCreateDir(t, root, firstFolderName)
		_ = mustCreateDir(t, first, firstNestedFolderName)
		_ = mustCreateDir(t, first, secondNestedFolderName)
		_ = mustCreateFile(t, root, filename)

		dirs, err := root.Dirs()
		assertNoError(t, err)
		assertEqual(t, len(dirs), 1, "wrong number of dirs")
	})

	t.Run("list files", func(t *testing.T) {
		_, _, root := initFS()

		folder := mustCreateDir(t, root, "folder")
		_ = mustCreateFile(t, folder, "nested.txt")

		_ = mustCreateFile(t, root, "foo.txt")
		_ = mustCreateFile(t, root, "bar.txt")

		files, err := root.Files()
		assertNoError(t, err)
		assertEqual(t, len(files), 2, "wrong number of files")
	})
}