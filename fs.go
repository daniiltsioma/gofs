// Package gofs provides tools for a Go file system.
package gofs

// FileSystemNode describes functions available for
// both Dirs and Files.
type FileSystemNode interface {
	// Path returns the full path to the [FileSystemNode],
	// relative to the root.
	Path() string
}

// Dir defines a directory in the file system.
type Dir struct {
	Name   string
	Parent *Dir
}

// Path returns the full path to the directory,
// relative to the root node.
func (d Dir) Path() string {
	if d.Parent == nil {
		return "/"
	}
	return d.Parent.Path() + d.Name + "/"
}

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