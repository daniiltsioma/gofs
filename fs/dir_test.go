package gofs

import (
	"errors"
	"testing"
)

func TestDir(t *testing.T) {
	t.Run("creates new directory with no parent", func(t *testing.T) {
		dir := mustDir(t, "", nil)

		assertEqual(t, dir.Path(), "/")
	})

	t.Run("creates new directory with parent", func(t *testing.T) {
		dir := mustDir(t, "", nil)
		child := mustDir(t, "hello", dir)

		assertParentChildDir(t, dir, child)
		assertEqual(t, child.Path(), "/hello/")
	})

	t.Run("creates new nested directory", func(t *testing.T) {
		dir := mustDir(t, "", nil)
		hello := mustDir(t, "hello", dir)
		world := mustDir(t, "world", hello)
		foo := mustDir(t, "foo", world)

		assertEqual(t, foo.Path(), "/hello/world/foo/")
	})

	t.Run("returns the path to the root directory", func(t *testing.T) {
		root := mustDir(t, "", nil)

		assertEqual(t, root.Path(), "/")
	})

	t.Run("returns the path to the top-level directory", func(t *testing.T) {
		root := mustDir(t, "", nil)
		dir := mustDir(t, "folder", root)

		assertEqual(t, dir.Path(), "/folder/")
	})

	t.Run("returns the path to the nested directory", func(t *testing.T) {
		root := mustDir(t, "", nil)
		hello := mustDir(t, "hello", root)
		world := mustDir(t, "world", hello)
		foo := mustDir(t, "foo", world)

		assertEqual(t, foo.Path(), "/hello/world/foo/")
	})

	t.Run("lists the contents of an empty directory", func(t *testing.T) {
		dir := mustDir(t, "", nil)
		assertEqual(t, dir.List(0), "")
	})

	t.Run("lists nested directories", func(t *testing.T) {
		dir := mustDir(t, "", nil)
		_ = mustDir(t, "docs", dir)
		_ = mustDir(t, "photos", dir)
		_ = mustDir(t, "etc", dir)

		expected := `docs/
photos/
etc/
`
		assertEqual(t, dir.List(0), expected)
	})

	t.Run("list nested directories and files", func(t *testing.T) {
		dir := mustDir(t, "", nil)

		docs := mustDir(t, "docs", dir)

		_ = mustFile(t, "essay.txt", docs)
		_ = mustFile(t, "contract.pdf", docs)

		expected := `docs/
	essay.txt
	contract.pdf
`
		assertEqual(t, dir.List(0), expected)
	})

	t.Run("multiple levels of nesting", func(t *testing.T) {
		dir := mustDir(t, "", nil)

		docs := mustDir(t, "docs", dir)

		docs2024 := mustDir(t, "2024", docs)
		docs2025 := mustDir(t, "2025", docs)
		
		essay := mustFile(t, "essay.txt", docs2024)
		assertParentChildFile(t, docs2024, essay)
		_ = mustFile(t, "contract.pdf", docs2024)

		_ = mustFile(t, "diploma.pdf", docs2025)

		_ = mustDir(t, "temp", dir)

		images := mustDir(t, "images", dir)

		_ = mustFile(t, "family.png", images)
		_ = mustFile(t, "index.html", dir)

		expected := `docs/
	2024/
		essay.txt
		contract.pdf
	2025/
		diploma.pdf
temp/
images/
	family.png
index.html
`

		assertEqual(t, dir.List(0), expected)
	})

	t.Run("does not create a folder with existing name and the same parent", func(t *testing.T) {
		root := mustDir(t, "", nil)

		_ = mustDir(t, "hello", root)
		folder2, err := NewDir("hello", root)

		if folder2 != nil {
			t.Fatalf("expected folder to be nil, got %s", folder2.Name)
		}
		assertError(t, err, ErrDirExists{"hello"})
	})

	t.Run("creates a folder with same name but different parent", func(t *testing.T) {
		root := mustDir(t, "", nil)
		foo := mustDir(t, "foo", root)
		bar := mustDir(t, "bar", root)

		_ = mustDir(t, "hello", foo)
		_, err := NewDir("hello", bar)

		assertNoError(t, err)
	})
}

func mustDir(t *testing.T, name string, parent *Dir) *Dir {
	t.Helper()
	d, err := NewDir(name, parent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return d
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

	isChild := false
	for _, dir := range parent.Dirs {
		if dir == child {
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