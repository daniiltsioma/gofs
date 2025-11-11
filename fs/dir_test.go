package gofs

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

		if d.Name != name {
			t.Errorf("expected the same name %q, got %q", dir.Name, name)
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
		_, err := root.CreateFile(fileName)
		if err != nil {
			t.Fatalf("failed to create file %s: %v", fileName, err)
		}
	})

	t.Run("does not create duplicate file", func(t *testing.T) {
		root := NewDir("")
		fileName := "file.txt"
		_ = mustCreateFile(t, root, fileName)
		_, err := root.CreateFile(fileName)
		assertError(t, err, ErrFileExists{fileName})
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

	if child.Parent != parent {
		t.Errorf("%s is not the parent of %s", parent.Name, child.Name)
	}

	if _, ok := parent.Dirs[child.Name]; !ok {
		t.Errorf("%s is missing from the list of %s's children", child.Name, parent.Name)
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