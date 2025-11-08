// Package gofs provides tools for a Go file system.
package gofs

import "testing"

func TestFile(t *testing.T) {
	t.Run("returns the path for a standalone file", func(t *testing.T) {
		file := NewFile("file.txt", nil)
		assertEqual(t, file.Path(), "file.txt")
	})

	t.Run("returns the path for a nested file", func(t *testing.T) {
		dir := NewDir("", nil)
		photos := NewDir("photos", dir)
		graduation := NewDir("graduation", photos)

		file := NewFile("IMG_101.png", graduation)
		assertParentChildFile(t, graduation, file)
		assertEqual(t, file.Path(), "/photos/graduation/IMG_101.png")
	})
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