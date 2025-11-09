package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	gofs "github.com/daniiltsioma/gofs/fs"
)

type FileSystemServer struct {
	root *gofs.Dir
}

func NewFileSystemServer() (*FileSystemServer, error) {
	root, err := gofs.NewDir("/", nil)
	if err != nil {
		return nil, errors.New("failed to create root directory")
	}
	return &FileSystemServer{root}, nil
}

func (f *FileSystemServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res := ""

	switch r.Method {
	case "GET":
		res += "\n"
		res += f.root.List(0)
	case "POST":
		// TODO: refactor for sure

		// check if we are creating a dir (if false - creating a file)
		isDir := r.URL.Path[len(r.URL.Path)-1] == '/'

		parts := strings.Split(r.URL.Path, "/")
		// if creating a folder:
		// ignore first and last part (before 1st and after last slash)
		if isDir {
			parts = parts[1:len(parts)-1]
		} else {
			// if file - remove the "" before slash
			if parts[0] == "" {
				parts = parts[1:]
			}
		}

		parent := f.root
		path := "/"
		// recursively create folders
		for i, partName := range parts {
			path += partName + "/"
			// check if current folder already exists
			exists := false
			for _, dir := range parent.Dirs {
				if dir.Name == partName {
					parent = dir
					exists = true
				}
			}
			if exists {
				// if this is a target - we are trying to create a duplicate.
				if i == len(parts) - 1 {
					w.WriteHeader(http.StatusBadRequest)
					io.WriteString(w, fmt.Sprintf("folder %s already exists", path))
				}

				continue
			}

			// check if we are at the target
			if i == len(parts) - 1 {
				// check if creating a file
				if !isDir {
					_, err := gofs.NewFile(partName, parent)
					if err != nil {
						w.WriteHeader(http.StatusBadRequest)
						io.WriteString(w, fmt.Sprintf("failed to create file %s: %v", path, err))
					} else {
						w.WriteHeader(http.StatusCreated)
						break
					}
				}
			}

			dir, err := gofs.NewDir(partName, parent)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, fmt.Sprintf("failed to create folder %s: %v", path, err))
			} else {
				parent = dir
			}
		}
		w.WriteHeader(http.StatusCreated)
	}

	io.WriteString(w, res)
}
