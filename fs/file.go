// Package gofs provides tools for a Go file system.
package gofs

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