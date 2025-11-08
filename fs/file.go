// Package gofs provides tools for a Go file system.
package gofs

import "fmt"

type ErrFileExists struct {
	Name string
}

func (e ErrFileExists) Error() string {
	return fmt.Sprintf("file %q already exists", e.Name)
}

// File defines a file in the file system.
type File struct {
	Name   string
	Parent *Dir
}


// NewFile creates a new file.
// If parent is specified, the file is placed in a folder.
func NewFile(name string, parent *Dir) (*File, error) {
	file := File{
		Name: name,
		Parent: parent,
	}

	// check if file with such name already exists
	// under the same parent
	if parent != nil {
		for _, file := range parent.Files {
			if file.Name == name {
				return nil, ErrFileExists{Name: name}
			}
		}
	}

	// add to parent's Files slice
	if parent != nil {
		parent.Files = append(parent.Files, &file)
	}

	return &file, nil
}

// Path returns the full path to the file,
// relative to the root node.
func (f File) Path() string {
	if f.Parent == nil {
		return f.Name
	}
	return f.Parent.Path() + f.Name
}