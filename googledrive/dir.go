package googledrive

import (
	"fmt"

	"google.golang.org/api/drive/v3"
)


type DriveDir struct {
	srv   DriveService
	Id 	  string
	
	name   string
	parent *DriveDir
	dirs   map[string]*DriveDir
	files  map[string]*DriveFile
}

// NewDriveDir creates a new Drive directory.
func NewDriveDir(srv DriveService, name string) *DriveDir {
	return &DriveDir{
		srv: srv,
		name: name,
		dirs: map[string]*DriveDir{},
		files: map[string]*DriveFile{},
	}
}

// Path returns the virtual path to a Drive directory.
func (d DriveDir) Path() string {
	if d.parent == nil {
		return "/"
	}
	return d.parent.Path() + d.name + "/"
}

// CreateDir creates a child directory.
func (d *DriveDir) CreateDir(name string) (*DriveDir, error) {
	if _, ok := d.dirs[name]; ok {
		return nil, fmt.Errorf("folder %s exists", name)
	}

	dir := NewDriveDir(d.srv, name)

	d.dirs[name] = dir
	dir.parent = d

	// upload to drive	
	folder := &drive.File{
		Name: dir.name,
		MimeType: folderMimeType,
	}
	driveFolder, _ := dir.srv.CreateFile(folder)
	dir.Id = driveFolder.Id

	return dir, nil
}

// GetDirectory finds a child directory. Returns error if not found.
func (d *DriveDir) GetDirectory(name string) (*DriveDir, error) {
	dir, ok := d.dirs[name]
	if !ok {
		return nil, fmt.Errorf("folder %s does not exist", name)
	}
	return dir, nil
}

// Delete deletes the folder and all its contents.
func (d *DriveDir) Delete() error {
	for _, dir := range d.dirs {
		err := dir.Delete()
		if err != nil {
			return fmt.Errorf("error deleting folder %s: %v", d.name, err)
		}
	}

	delete(d.parent.dirs, d.name)
	err := d.srv.DeleteFile(d.Id)
	if err != nil {
		return fmt.Errorf("error deleting folder %s: %v", d.name, err)
	}
	return nil
}

// Move moves the folder to the destination.
func (d *DriveDir) Move(to *DriveDir) error {
	if _, ok := to.dirs[d.name]; ok {
		return fmt.Errorf("folder %s already exists in %s/", d.name, to.name)
	}
	to.dirs[d.name] = d

	delete(d.parent.dirs, d.name)
	d.parent = to

	err := d.srv.Move(d.Id, to.Id)
	if err != nil {
		return fmt.Errorf("error moving folder: %v", err)
	}

	return nil
}