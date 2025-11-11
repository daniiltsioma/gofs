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
func NewFile(name string) *File {
	return &File{
		Name: name,
	}
}

// Path returns the full path to the file,
// relative to the root node.
func (f File) Path() string {
	if f.Parent == nil {
		return f.Name
	}
	return f.Parent.Path() + f.Name
}