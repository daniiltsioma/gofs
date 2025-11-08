// Package gofs provides tools for a Go file system.
package gofs

import (
	"fmt"
	"strings"
)

type ErrDirExists struct {
	Name string
}

func (e ErrDirExists) Error() string {
	return fmt.Sprintf("directory %q already exists", e.Name)
}

// Dir defines a directory in the file system.
type Dir struct {
	Name     string
	Parent   *Dir
	Dirs	 []*Dir
	Files	 []*File
}

// NewDir creates a new directory with a specified parent.
// Parent might be nil.
func NewDir(name string, parent *Dir) (*Dir, error) {
	dir := Dir{
		Name: name,
		Parent: parent,
	}

	// check if folder with such name already exists
	if parent != nil {
		for _, dir := range parent.Dirs {
			if dir.Name == name {
				return nil, ErrDirExists{Name: name}
			}
		}
	}

	// add to parent's Dirs slice
	if parent != nil {
		parent.Dirs = append(parent.Dirs, &dir)
	}

	return &dir, nil
}

// Path returns the full path to the directory,
// relative to the root node.
func (d Dir) Path() string {
	if d.Parent == nil {
		return "/"
	}
	return d.Parent.Path() + d.Name + "/"
}

// List returns the list of contents of a directory.
func (d Dir) List(tabs int) string {
	if len(d.Dirs) == 0 && len(d.Files) == 0 {
		return ""
	}

	list := ""

	if tabs > 0 {
		list += "\n"
	}

	for _, child := range d.Dirs {
		list += strings.Repeat("\t", tabs) + child.Name + "/"

		childList := child.List(tabs + 1)
		if len(childList) > 0 {
			list += childList
		} else {
			list += "\n"
		}
	}

	for _, file := range d.Files {
		list += fmt.Sprintf("%s%s\n", strings.Repeat("\t", tabs), file.Name)
	}
	return list
}