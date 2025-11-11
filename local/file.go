// Package gofs provides tools for a Go file system.
package gofs

import "fmt"

type ErrFileExists struct {Name string}
func (e ErrFileExists) Error() string {
	return fmt.Sprintf("file %q already exists", e.Name)
}

type ErrFileDoesNotExist struct {Name string} 
func (e ErrFileDoesNotExist) Error() string {
	return fmt.Sprintf("file %s does not exist", e.Name)
}

type ErrFileExistsInDestination struct {
	Name 	 string
	DestName string
}
func (e ErrFileExistsInDestination) Error() string {
	return fmt.Sprintf("file %q exists inside %s/", e.Name, e.DestName)
}

// File defines a file in the file system.
type File struct {
	Name   string
	Parent *Dir

	size   int
}


// NewFile creates a new file.
func NewFile(name string, size int) *File {
	return &File{
		Name: name,
		size: size,
	}
}

// Size returns the size of the file.
func (f File) Size() int {
	return f.size
}

// SetSize sets the size of the file.
func (f *File) SetSize(size int) {
	f.size = size
}

// Path returns the full path to the file,
// relative to the root node.
func (f File) Path() string {
	if f.Parent == nil {
		return f.Name
	}
	return f.Parent.Path() + f.Name
}

// Move moves file into destination.
// Side effects in both source and destination Dirs.
func (f *File) Move(destination *Dir) error {
	if _, ok := destination.Files[f.Name]; ok {
		return ErrFileExistsInDestination{f.Name, destination.Name()}
	}

	destination.Files[f.Name] = f

	delete(f.Parent.Files, f.Name)

	f.Parent = destination

	return nil
}