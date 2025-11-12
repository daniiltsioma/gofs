package googledrive

import (
	"fmt"

	"google.golang.org/api/drive/v3"
)

type DriveFile struct {
	srv  DriveService
	id   string

	name   string
	parent *DriveDir
}

// NewDriveFile creates an instance of DriveFile.
func NewDriveFile(name string) *DriveFile {
	return &DriveFile{
		name: name,
	}
}

// CreateFile creates a file inside the directory.
func (d *DriveDir) CreateFile(name string) (*DriveFile, error) {
	if _, ok := d.files[name]; ok {
		return nil, fmt.Errorf("file %s exists", name)
	}

	file := NewDriveFile(name)

	file.parent = d
	d.files[name] = file
	
	file.srv = d.srv
	
	fileData := &drive.File{
		Name: file.name,
		MimeType: textMimeType,
		Parents: []string{d.Id},
	}
	driveFile, err := file.srv.CreateFile(fileData)
	if err != nil {
		return nil, fmt.Errorf("error creating file %s: %v", file.name, err)
	}
	file.id = driveFile.Id

	return file, nil
}

// GetFile finds a file in the directory.
func (d *DriveDir) GetFile(name string) (*DriveFile, error) {
	file, ok := d.files[name]
	if !ok {
		return nil, fmt.Errorf("file %s does not exist", name)
	}
	return file, nil
}

// Delete deletes a file.
func (f *DriveFile) Delete() error {
	delete(f.parent.files, f.name)

	err := f.srv.DeleteFile(f.id)
	if err != nil {
		return fmt.Errorf("error deleting a file: %v", err)
	}

	return nil
}

// Move moves the file into destination.
func (f *DriveFile) Move(to *DriveDir) error {
	// check that file with same name does not exist in the destination folder.
	if _, ok := to.files[f.name]; ok {
		return fmt.Errorf("file %s already exists", f.name)
	}

	delete(f.parent.files, f.name)
	f.parent = to
	to.files[f.name] = f

	// move on the server
	err := f.srv.Move(f.id, to.Id)
	if err != nil {
		return fmt.Errorf("error moving file: %v", err)
	}

	return nil
}
