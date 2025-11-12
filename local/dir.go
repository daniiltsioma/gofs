// Package gofs provides tools for a Go file system.
package gofs

import (
	"fmt"
)

type ErrDirExists struct {Name string}
func (e ErrDirExists) Error() string {
	return fmt.Sprintf("directory %q already exists", e.Name)
}

type ErrDirDoesNotExist struct {Name string}
func (e ErrDirDoesNotExist) Error() string {
	return fmt.Sprintf("directory %q does not exist", e.Name)
}

type ErrDirNotEmpty struct {Name string}
func (e ErrDirNotEmpty) Error() string {
	return fmt.Sprintf("directory %q not empty", e.Name)
}

type ErrDirExistsInDestination struct {
	Name 	 string
	DestName string
}
func (e ErrDirExistsInDestination) Error() string {
	return fmt.Sprintf("directory %q exists inside %q/", e.Name, e.DestName)
}

// Dir defines a directory in the file system.
type Dir struct {
	name     string
	parent   *Dir
	dirs	 map[string]*Dir
	files	 map[string]*File
}

// NewDir creates a new directory.
func NewDir(name string) *Dir {
	return &Dir{
		name: name, 
		dirs: map[string]*Dir{},
		files: map[string]*File{},
	}
}

// Name returns the name of the directory.
func (d Dir) Name() string {
	return d.name
}

// Path returns the full path to the directory,
// relative to the root node.
func (d Dir) Path() string {
	if d.parent == nil {
		return "/"
	}
	return d.parent.Path() + d.name + "/"
}

// Size returns the size of the folder, calculated on-demand.
func (d Dir) Size() int {
	size := 0

	for _, dir := range d.dirs {
		size += dir.Size()
	}

	for _, f := range d.files {
		size += f.Size()
	}

	return size
}

// CreateDir creates a child directory.
// Returns an error if a sibling folder with such name already exists.
func (d *Dir) CreateDir(name string) (*Dir, error) {
	for _, dir := range d.dirs {
		if dir.Name() == name {
			return nil, ErrDirExists{name}
		}
	}

	newDir := NewDir(name)
	newDir.parent = d

	d.dirs[name] = newDir
	
	return newDir, nil
}

// Find finds a directory (shallow).
func (d *Dir) Find(name string) (dir *Dir, ok bool) {
	dir, ok = d.dirs[name]
	return
}

// DeleteDir deletes an empty directory.
func (d *Dir) DeleteDir(name string) error {
	dir, ok := d.dirs[name]
	if !ok {
		return ErrDirDoesNotExist{name}
	}

	if len(dir.dirs) > 0 || len(dir.files) > 0 {
		return ErrDirNotEmpty{name}
	}

	delete(d.dirs, name)

	return nil
}

// DeleteRecursive deletes directory and all its contents.
func (d *Dir) DeleteRecursive(name string) error {
	dir, ok := d.dirs[name]
	if !ok {
		return ErrDirDoesNotExist{name}
	}

	for _, nestedDir := range dir.dirs {
		d.DeleteRecursive(nestedDir.Name())
	}

	delete(d.dirs, name)
	
	return nil
}

// CreateFile creates a file in the directory.
func (d *Dir) CreateFile(name string) (file *File, err error) {
	for _, f := range d.files {
		if f.name == name {
			return nil, ErrFileExists{name}
		}
	}

	file = NewFile(name, 10)
	d.files[name] = file

	file.parent = d

	return file, nil
}

// FindFile finds a fild by exact match in the name.
func (d *Dir) FindFile(name string) (file *File, ok bool) {
	file, ok = d.files[name]
	return
}

// DeleteFile deletes a file from the directory.
// Returns an error if file not found.
func (d *Dir) DeleteFile(name string) error {
	_, ok := d.files[name]
	if !ok {
		return ErrFileDoesNotExist{name}
	}

	delete(d.files, name)

	return nil
}

// Move moves the directory into destination.
func (d *Dir) Move(destination *Dir) error {
	if _, ok := destination.dirs[d.name]; ok {
		return ErrDirExistsInDestination{d.name, destination.Name()}
	}

	destination.dirs[d.name] = d

	delete(d.parent.dirs, d.name)

	d.parent = destination

	return nil	
}