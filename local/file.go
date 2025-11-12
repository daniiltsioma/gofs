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
	name   string
	parent *Dir

	size   int
}


// NewFile creates a new file.
func NewFile(name string, size int) *File {
	return &File{
		name: name,
		size: size,
	}
}

// Name returns the name of the file.
func (f File) Name() string {
	return f.name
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
	if f.parent == nil {
		return f.name
	}
	return f.parent.Path() + f.name
}

// Move moves file into destination.
// Side effects in both source and destination Dirs.
func (f *File) Move(destination *Dir) error {
	if _, ok := destination.files[f.name]; ok {
		return ErrFileExistsInDestination{f.name, destination.Name()}
	}

	destination.files[f.name] = f

	delete(f.parent.files, f.name)

	f.parent = destination

	return nil
}