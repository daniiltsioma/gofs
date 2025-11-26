package local

import (
	"errors"
	"testing"
)

func TestDir(t *testing.T) {
	t.Run("returns root path", func(t *testing.T) {
		root := NewDir("")
		assertEqual(t, root.Path(), "/")
	})

	t.Run("creates new directory in root", func(t *testing.T) {
		root := NewDir("")
		folder := mustCreateDir(t, root, "folder")
		assertParentChildDir(t, root, folder)
	})

	t.Run("returns path to the nested folder", func(t *testing.T) {
		root := NewDir("")
		folder := mustCreateDir(t, root, "folder")

		assertEqual(t, folder.Path(), "/folder/")
	})

	t.Run("does not create a duplicate directory", func(t *testing.T) {
		root := NewDir("")
		_ = mustCreateDir(t, root, "hello")
		_, err := root.CreateDir("hello")
		assertError(t, err, ErrDirExists{"hello"})
	})

	t.Run("finds a child directory", func(t *testing.T) {
		root := NewDir("")
		name := "hello"
		dir := mustCreateDir(t, root, "hello")

		d, ok := root.Find(name)
		if !ok {
			t.Fatalf("expected folder %s to be found", name)
		}

		if d != dir {
			t.Errorf("expected pointer to point to the same directory")
		}

		if d.Name() != name {
			t.Errorf("expected the same name %q, got %q", dir.Name(), name)
		}
	})

	t.Run("does not find a non-existing directory", func(t *testing.T) {
		root := NewDir("")
		_ = mustCreateDir(t, root, "foo")

		d, ok := root.Find("bar")
		if ok {
			t.Fatal("expected folder bar not to be found")
		}

		if d != nil {
			t.Fatal("expected to get a nil pointer")
		}
	})

	t.Run("deletes an empty folder", func(t *testing.T) {
		root := NewDir("")
		folderName := "folder"
		_ = mustCreateDir(t, root, folderName)

		err := root.DeleteDir(folderName)
		assertNoError(t, err)

		if _, ok := root.Find(folderName); ok {
			t.Fatalf("expected folder %q to be deleted", folderName)
		}
	})

	t.Run("does not delete a folder with children", func(t *testing.T) {
		root := NewDir("")
		folderName := "folder"
		nestedFolderName := "nested"

		folder := mustCreateDir(t, root, folderName)
		_ = mustCreateDir(t, folder, nestedFolderName)

		err := root.DeleteDir(folderName)
		assertError(t, err, ErrDirNotEmpty{folderName})

		if _, ok := root.Find(folderName); !ok {
			t.Fatalf("did not expect folder %s to be deleted", folderName)
		}
	})

	t.Run("deletes a folder recursively", func(t *testing.T) {
		root := NewDir("")
		folderName := "folder"
		nestedFolderName := "nested"

		folder := mustCreateDir(t, root, folderName)
		_ = mustCreateDir(t, folder, nestedFolderName)

		err := root.DeleteRecursive(folderName)
		assertNoError(t, err)
		if _, ok := root.Find(folderName); ok {
			t.Fatalf("expected folder %s to be deleted", folderName)
		}
	})

	t.Run("creates a file in the folder", func(t *testing.T)  {
		root := NewDir("")
		fileName := "file.txt"
		file, err := root.CreateFile(fileName)
		if err != nil {
			t.Fatalf("failed to create file %s: %v", fileName, err)
		}
		assertParentChildFile(t, root, file)
	})

	t.Run("does not create duplicate file", func(t *testing.T) {
		root := NewDir("")
		fileName := "file.txt"
		_ = mustCreateFile(t, root, fileName)
		_, err := root.CreateFile(fileName)
		assertError(t, err, ErrFileExists{fileName})
	})

	t.Run("finds an existing file in the directory", func(t *testing.T) {
		root := NewDir("")
		fileName := "file.txt"
		file := mustCreateFile(t, root, fileName)
		
		foundFile, ok := root.FindFile(fileName)

		if !ok {
			t.Errorf("expected to find %q", fileName)
		}

		if foundFile.Name() != fileName {
			t.Errorf("expected file name %q got %q", fileName, file.Name())
		}

		if file != foundFile {
			t.Error("expected two files to point to the same pointer")
		}
	})

	t.Run("does not find a non-existing file", func(t *testing.T) {
		root := NewDir("")
		fileName := "file.txt"
		_ = mustCreateFile(t, root, fileName)

		searchName := "foo.txt"
		foundFile, ok := root.FindFile(searchName)

		if ok {
			t.Errorf("did not expect to find %s", searchName)
		}

		if foundFile != nil {
			t.Error("did not expect a non-nil pointer")
		}
	})

	t.Run("deletes an existing file", func(t *testing.T) {
		root := NewDir("")
		fileName := "file.txt"
		_ = mustCreateFile(t, root, fileName)

		err := root.DeleteFile(fileName)
		assertNoError(t, err)

		if _, ok := root.Find(fileName); ok {
			t.Fatalf("expected file %q to be deleted", fileName)
		}
	})

	t.Run("does not delete a non-existing file", func(t *testing.T) {
		root := NewDir("")
		fileName := "file.txt"
		_ = mustCreateFile(t, root, fileName)

		otherName := "foo.txt"
		err := root.DeleteFile(otherName)
		assertError(t, err, ErrFileDoesNotExist{otherName})

		if _, ok := root.Find(fileName); ok {
			t.Fatalf("expected file %q to be deleted", fileName)
		}
	})

	t.Run("moves a folder", func(t *testing.T) {
		root := NewDir("")

		firstFolderName := "first"
		secondFolderName := "second"
		nestedFolderName := "nested"
		
		source := mustCreateDir(t, root, firstFolderName)
		destination := mustCreateDir(t, root, secondFolderName)

		nestedFolder := mustCreateDir(t, source, nestedFolderName)

		err := nestedFolder.Move(destination)

		assertNoError(t, err)
		assertParentChildDir(t, destination, nestedFolder)

		if _, ok := source.Find(nestedFolderName); ok {
			t.Errorf("did not expect to find %s/ inside %s/", nestedFolderName, source.Name())
		}
		if _, ok := destination.Find(nestedFolderName); !ok {
			t.Errorf("expected to find %s/ inside %s/", nestedFolderName, destination.Name())
		}

		expectedPath := destination.Path() + nestedFolderName + "/"
		assertEqual(t, nestedFolder.Path(), expectedPath)
	})

	t.Run("does not move if destination already has a folder with such name", func(t *testing.T) {
		root := NewDir("")
		firstFolderName := "first"
		secondFolderName := "second"
		nestedFolderName := "nested"

		source := mustCreateDir(t, root, firstFolderName)
		destination := mustCreateDir(t, root, secondFolderName)
		
		sourceNested := mustCreateDir(t, source, nestedFolderName)
		destNested := mustCreateDir(t, destination, nestedFolderName)

		err := sourceNested.Move(destination)
		assertError(t, err, ErrDirExistsInDestination{nestedFolderName, destination.Name()})

		assertParentChildDir(t, source, sourceNested)
		assertParentChildDir(t, destination, destNested)		

		if _, ok := source.Find(nestedFolderName); !ok {
			t.Errorf("expected %s/ to remain in %s/", nestedFolderName, firstFolderName)
		}	
	})

	t.Run("empty directory has size 0", func(t *testing.T) {
		root := NewDir("")
		
		got := root.Size()
		want := 0

		if got != want {
			t.Errorf("wrong size, got %d want %d", got, want)
		}
	})

	t.Run("calculates the size", func(t *testing.T) {
		root := NewDir("")
		file := mustCreateFile(t, root, "foo.txt")
		file.SetSize(10)
		
		nested := mustCreateDir(t, root, "nested")
		nestedFile := mustCreateFile(t, nested, "bar.txt")
		nestedFile.SetSize(5)

		got := root.Size()
		want := 15

		if got != want {
			t.Errorf("wrong size, got %d want %d", got, want)
		}
	})
}

func mustCreateDir(t *testing.T, parent *Dir, name string) *Dir {
	t.Helper()

	dir, err := parent.CreateDir(name)
	if err != nil {
		t.Fatalf("failed to create dir %q: %v", name, err)
	}
	return dir
}

func mustCreateFile(t *testing.T, parent *Dir, name string) *File {
	t.Helper()

	file, err := parent.CreateFile(name)
	if err != nil {
		t.Fatalf("failed to create dir %q: %v", name, err)
	}
	return file
}

func assertEqual(t *testing.T, got, want string) {
	t.Helper()
	
	if got != want {
		t.Errorf("incorrect result got %s want %s", got, want)
	}
}

func assertParentChildDir(t *testing.T, parent, child *Dir) {
	t.Helper()

	if child.parent != parent {
		t.Errorf("%s is not the parent of %s", parent.Name(), child.Name())
	}

	if _, ok := parent.dirs[child.Name()]; !ok {
		t.Errorf("%s is missing from the list of %s's children", child.Name(), parent.Name())
	}
}

func assertParentChildFile(t *testing.T, parent *Dir, child *File) {
	t.Helper()

	if child.parent != parent {
		t.Errorf("%s is not the parent of %s", parent.Name(), child.Name())
	}

	if _, ok := parent.files[child.Name()]; !ok {
		t.Errorf("%s is missing from the list of %s's files", child.Name(), parent.Name())
	}
}

func assertError(t *testing.T, got, want error) {
	t.Helper()

	if got == nil {
		t.Errorf("expected error but got none, want %q", want.Error())
	}
	if !errors.Is(got, want) {
		t.Errorf("unexpected error, got %s want %s", got.Error(), want.Error())
	}
}

func assertNoError(t *testing.T, got error) {
	t.Helper()

	if got != nil {
		t.Errorf("expected no error but got one: %s", got.Error())
	}
}