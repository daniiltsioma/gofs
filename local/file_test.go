// Package gofs provides tools for a Go file system.
package gofs

import "testing"

func TestFile(t *testing.T) {
	t.Run("creates a standalone file", func(t *testing.T) {
		file := NewFile("file.txt", 0)
		assertEqual(t, file.Path(), "file.txt")
	})

	t.Run("moves the file into destination", func(t *testing.T) {
		root := NewDir("")
		firstFolderName := "first"
		secondFolderName := "second"
		fileName := "foo.txt"

		source := mustCreateDir(t, root, firstFolderName)
		destination := mustCreateDir(t, root, secondFolderName)
		sourceFile := mustCreateFile(t, source, fileName)

		err := sourceFile.Move(destination)

		assertNoError(t, err)

		if _, ok := source.FindFile(fileName); ok {
			t.Errorf("did not expect to find %s/ inside %s/", fileName, source.Name())
		}
		if _, ok := destination.FindFile(fileName); !ok {
			t.Errorf("expected to find %s/ inside %s/", fileName, destination.Name())
		}

		expectedPath := destination.Path() + fileName
		assertEqual(t, sourceFile.Path(), expectedPath)
	})

	t.Run("does not move if a file already exists in the destination", func(t *testing.T) {
		root := NewDir("")
		firstFolderName := "first"
		secondFolderName := "second"
		fileName := "foo.txt"

		source := mustCreateDir(t, root, firstFolderName)
		destination := mustCreateDir(t, root, secondFolderName)
		sourceFile := mustCreateFile(t, source, fileName)
		destFile := mustCreateFile(t, destination, fileName)

		err := sourceFile.Move(destination)
		assertError(t, err, ErrFileExistsInDestination{fileName, destination.Name()})
		assertParentChildFile(t, source, sourceFile)
		assertParentChildFile(t, destination, destFile)
	})
}