// Package gofs provides tools for a Go file system.
package gofs

// File defines a file in the file system.
type File struct {
	Name   string
	Parent *Dir
}

// Path returns the full path to the file,
// relative to the root node.
func (f File) Path() string {
	if f.Parent == nil {
		return f.Name
	}
	return f.Parent.Path() + f.Name
}