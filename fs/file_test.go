// Package gofs provides tools for a Go file system.
package gofs

import "testing"

func TestFile(t *testing.T) {
	cases := []struct{
		name string
		got  func() string	
		want string
	}{
		{
			name: "returns the path for a standalone file",
			got: func() string {
				file := NewFile("file.txt", nil)
				return file.Path()
			},
			want: "file.txt",
		},
		{
			name: "return the path for a nested file",
			got: func() string {
				dir := NewDir("", nil)
				photos := NewDir("photos", dir)
				graduation := NewDir("graduation", photos)

				file := NewFile("IMG_101.png", graduation)
				assertParentChildFile(t, graduation, file)

				return file.Path()
			},
			want: "/photos/graduation/IMG_101.png",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			val := c.got()
			if val != c.want {
				t.Errorf("incorrect result got %s want %s", val, c.want)
			}
		})
	}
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