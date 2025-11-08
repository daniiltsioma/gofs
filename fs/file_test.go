// Package gofs provides tools for a Go file system.
package gofs

import "testing"

func TestFile(t *testing.T) {
	t.Run("returns the path for a standalone file", func(t *testing.T) {
		file := mustFile(t, "file.txt", nil)
		assertEqual(t, file.Path(), "file.txt")
	})

	t.Run("returns the path for a nested file", func(t *testing.T) {
		dir := mustDir(t, "", nil)
		photos := mustDir(t, "photos", dir)
		graduation := mustDir(t, "graduation", photos)

		file := mustFile(t, "IMG_101.png", graduation)
		assertParentChildFile(t, graduation, file)
		assertEqual(t, file.Path(), "/photos/graduation/IMG_101.png")
	})
}

func mustFile(t *testing.T, name string, parent *Dir) *File {
	t.Helper()

	f, err := NewFile(name, parent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return f
}

func assertParentChildFile(t *testing.T, parent *Dir, child *File) {
	t.Helper()
	
	if child.Parent != parent {
		t.Errorf("%s is not the parent of %s", parent.Name, child.Name)
	}

	isChild := false
	for _, file := range parent.Files {
		if file == child {
			isChild = true
		}
	}
	if !isChild {
		parentName := parent.Name
		if parentName == "" {
			parentName = "root"
		}
		t.Errorf("%s is missing from the list of %s's children", child.Name, parentName)
	}
}