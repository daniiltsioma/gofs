package googledrive

import (
	"fmt"

	"google.golang.org/api/drive/v3"
)

const (
	folderMimeType = "application/vnd.google-apps.folder"
	textMimeType   = "text/plain"
)

type DriveService interface {
	CreateFile(*drive.File) (*drive.File, error)
	DeleteFile(fileId string) error
	Move(fileId string, toId string) error
}

type DriveFS struct {
	srv DriveService
	root *DriveDir
}

func NewDriveFS(srv DriveService) *DriveFS {
	return &DriveFS{
		srv: srv,
		root: NewDriveDir(srv, ""),
	}
}

// Root returns the root Drive directory of the file system.
func (fs *DriveFS) Root() *DriveDir {
	return fs.root
}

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

type DriveFile struct {
	srv  DriveService
	id   string

	name   string
	parent *DriveDir
}