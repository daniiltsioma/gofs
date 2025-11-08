package gofs

import "testing"

func TestDir(t *testing.T) {
	t.Run("creates new directory with no parent", func(t *testing.T) {
		dir := NewDir("", nil)
		assertEqual(t, dir.Path(), "/")
	})

	t.Run("creates new directory with parent", func(t *testing.T) {
		dir := NewDir("", nil)
		child := NewDir("hello", dir)
		assertParentChildDir(t, dir, child)
		assertEqual(t, child.Path(), "/hello/")
	})

	t.Run("creates new nested directory", func(t *testing.T) {
		dir := NewDir("", nil)
		hello := NewDir("hello", dir)
		world := NewDir("world", hello)
		foo := NewDir("foo", world)
		assertEqual(t, foo.Path(), "/hello/world/foo/")
	})

	t.Run("returns the path to the root directory", func(t *testing.T) {
		root := NewDir("", nil)
		assertEqual(t, root.Path(), "/")
	})

	t.Run("returns the path to the top-level directory", func(t *testing.T) {
		root := NewDir("", nil)
		dir := NewDir("folder", root)
		assertEqual(t, dir.Path(), "/folder/")
	})

	t.Run("returns the path to the nested directory", func(t *testing.T) {
		root := NewDir("", nil)
		hello := NewDir("hello", root)
		world := NewDir("world", hello)
		foo := NewDir("foo", world)
		assertEqual(t, foo.Path(), "/hello/world/foo/")
	})

	t.Run("lists the contents of an empty directory", func(t *testing.T) {
		dir := NewDir("", nil)
		assertEqual(t, dir.List(0), "")
	})

	t.Run("lists nested directories", func(t *testing.T) {
		dir := NewDir("", nil)
		_ = NewDir("docs", dir)
		_ = NewDir("photos", dir)
		_ = NewDir("etc", dir)

		expected := `docs/
photos/
etc/
`
		assertEqual(t, dir.List(0), expected)
	})

	t.Run("list nested directories and files", func(t *testing.T) {
		dir := NewDir("", nil)

		docs := NewDir("docs", dir)

		_ = NewFile("essay.txt", docs)
		_ = NewFile("contract.pdf", docs)

		expected := `docs/
	essay.txt
	contract.pdf
`
		assertEqual(t, dir.List(0), expected)
	})

	t.Run("multiple levels of nesting", func(t *testing.T) {
		dir := NewDir("", nil)

		docs := NewDir("docs", dir)

		docs2024 := NewDir("2024", docs)
		docs2025 := NewDir("2025", docs)
		
		essay := NewFile("essay.txt", docs2024)
		assertParentChildFile(t, docs2024, essay)
		_ = NewFile("contract.pdf", docs2024)

		_ = NewFile("diploma.pdf", docs2025)

		_ = NewDir("temp", dir)

		images := NewDir("images", dir)

		_ = NewFile("family.png", images)

		_ = NewFile("index.html", dir)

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
}

func assertEqual(t *testing.T, got, want string) {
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