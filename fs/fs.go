// Package gofs provides tools for a Go file system.
package gofs

import (
	"fmt"
	"strings"
)

// Dir defines a directory in the file system.
type Dir struct {
	Name     string
	Parent   *Dir
	Children []*Dir
	Files	 []*File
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
	if len(d.Children) == 0 && len(d.Files) == 0 {
		return ""
	}

	list := ""

	if tabs > 0 {
		list += "\n"
	}

	for _, child := range d.Children {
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