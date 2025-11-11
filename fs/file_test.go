// Package gofs provides tools for a Go file system.
package gofs

import "testing"

func TestFile(t *testing.T) {
	t.Run("creates a standalone file", func(t *testing.T) {
		file := NewFile("file.txt")
		assertEqual(t, file.Path(), "file.txt")
	})
}