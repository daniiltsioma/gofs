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

// Dir defines a directory in the file system.
type Dir struct {
	Name     string
	Parent   *Dir
	Dirs	 map[string]*Dir
	Files	 map[string]*File
}

// NewDir creates a new directory.
func NewDir(name string) *Dir {
	return &Dir{
		Name: name, 
		Dirs: map[string]*Dir{},
		Files: map[string]*File{},
	}
}

// Path returns the full path to the directory,
// relative to the root node.
func (d Dir) Path() string {
	if d.Parent == nil {
		return "/"
	}
	return d.Parent.Path() + d.Name + "/"
}

// CreateDir creates a child directory.
// Returns an error if a sibling folder with such name already exists.
func (d *Dir) CreateDir(name string) (*Dir, error) {
	for _, dir := range d.Dirs {
		if dir.Name == name {
			return nil, ErrDirExists{name}
		}
	}

	newDir := NewDir(name)
	newDir.Parent = d

	d.Dirs[name] = newDir
	
	return newDir, nil
}

func (d *Dir) Find(name string) (dir *Dir, ok bool) {
	dir, ok = d.Dirs[name]
	return
}

func (d *Dir) DeleteDir(name string) error {
	dir, ok := d.Dirs[name]
	if !ok {
		return ErrDirDoesNotExist{name}
	}

	if len(dir.Dirs) > 0 || len(dir.Files) > 0 {
		return ErrDirNotEmpty{name}
	}

	delete(d.Dirs, name)

	return nil
}

func (d *Dir) DeleteRecursive(name string) error {
	dir, ok := d.Dirs[name]
	if !ok {
		return ErrDirDoesNotExist{name}
	}

	for _, nestedDir := range dir.Dirs {
		d.DeleteRecursive(nestedDir.Name)
	}

	delete(d.Dirs, name)
	
	return nil
}

// CreateFile creates a file in the directory.
func (d *Dir) CreateFile(name string) (file *File, err error) {
	for _, f := range d.Files {
		if f.Name == name {
			return nil, ErrFileExists{name}
		}
	}

	file = NewFile(name)
	d.Files[name] = file

	return file, nil
}