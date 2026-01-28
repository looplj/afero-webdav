// Package webdav brings WebDAV files handling to afero
package webdav

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/afero"
	"github.com/studio-b12/gowebdav"
)

// Fs is an FS object backed by WebDAV.
type Fs struct {
	client *gowebdav.Client
}

// NewFs creates a new Fs instance from WebDAV server URL and credentials.
func NewFs(url, user, password string) *Fs {
	client := gowebdav.NewClient(url, user, password)
	return &Fs{
		client: client,
	}
}

// NewFsFromClient creates a new Fs instance from an existing WebDAV client.
func NewFsFromClient(client *gowebdav.Client) *Fs {
	return &Fs{
		client: client,
	}
}

// ErrNotImplemented is returned when this operation is not (yet) implemented.
var ErrNotImplemented = errors.New("not implemented")

// ErrNotSupported is returned when this operations is not supported by WebDAV.
var ErrNotSupported = errors.New("webdav doesn't support this operation")

// ErrAlreadyOpened is returned when the file is already opened.
var ErrAlreadyOpened = errors.New("already opened")

// ErrInvalidSeek is returned when the seek operation is not doable.
var ErrInvalidSeek = errors.New("invalid seek offset")

// Name returns the type of FS object this is: Fs.
func (*Fs) Name() string { return "webdav" }

// Create a file.
func (fs *Fs) Create(name string) (afero.File, error) {
	name = sanitizePath(name)

	// Create an empty file
	if err := fs.client.Write(name, []byte{}, 0o644); err != nil {
		return nil, err
	}

	return fs.OpenFile(name, os.O_WRONLY, 0o644)
}

// Mkdir makes a directory.
func (fs *Fs) Mkdir(name string, perm os.FileMode) error {
	name = sanitizePath(name)
	return fs.client.Mkdir(name, perm)
}

// MkdirAll creates a directory and all parent directories if necessary.
func (fs *Fs) MkdirAll(name string, perm os.FileMode) error {
	name = sanitizePath(name)
	return fs.client.MkdirAll(name, perm)
}

// Open a file for reading.
func (fs *Fs) Open(name string) (afero.File, error) {
	return fs.OpenFile(name, os.O_RDONLY, 0o644)
}

// OpenFile opens a file.
func (fs *Fs) OpenFile(name string, flag int, perm os.FileMode) (afero.File, error) {
	name = sanitizePath(name)
	file := NewFile(fs, name)

	// Reading and writing simultaneously is not well supported
	if flag&os.O_RDWR != 0 {
		return nil, ErrNotSupported
	}

	// Creating is basically a write
	if flag&os.O_CREATE != 0 {
		flag |= os.O_WRONLY
	}

	// Write mode
	if flag&os.O_WRONLY != 0 {
		return file, file.openWriteStream()
	}

	// Read mode - check if file exists and is not a directory
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if info.IsDir() {
		return file, nil
	}

	return file, file.openReadStream(0)
}

// Remove a file.
func (fs *Fs) Remove(name string) error {
	name = sanitizePath(name)
	if _, err := fs.Stat(name); err != nil {
		return err
	}

	return fs.client.Remove(name)
}

// RemoveAll removes a path and all its children.
func (fs *Fs) RemoveAll(name string) error {
	name = sanitizePath(name)
	return fs.client.RemoveAll(name)
}

// Rename a file.
func (fs *Fs) Rename(oldname, newname string) error {
	oldname = sanitizePath(oldname)
	newname = sanitizePath(newname)

	if oldname == newname {
		return nil
	}

	return fs.client.Rename(oldname, newname, true)
}

// Stat returns a FileInfo describing the named file.
func (fs *Fs) Stat(name string) (os.FileInfo, error) {
	name = sanitizePath(name)

	info, err := fs.client.Stat(name)
	if err != nil {
		return nil, &os.PathError{
			Op:   "stat",
			Path: name,
			Err:  err,
		}
	}

	return NewFileInfo(info.Name(), info.IsDir(), info.Size(), info.ModTime()), nil
}

// Chmod is not fully supported by WebDAV, but we accept the call without error.
func (fs *Fs) Chmod(name string, mode os.FileMode) error {
	// WebDAV doesn't have a standard way to change permissions
	// We just verify the file exists
	name = sanitizePath(name)
	_, err := fs.Stat(name)
	return err
}

// Chown is not supported by WebDAV.
func (Fs) Chown(string, int, int) error {
	return ErrNotSupported
}

// Chtimes is not supported by WebDAV.
func (Fs) Chtimes(string, time.Time, time.Time) error {
	return ErrNotSupported
}

// sanitizePath cleans up the path for WebDAV.
func sanitizePath(name string) string {
	if strings.TrimSpace(name) == "" {
		return "/"
	}

	// Clean the path
	out := filepath.Clean(name)

	// Preserve trailing slash for directories
	if strings.HasSuffix(name, string(filepath.Separator)) && len(out) > 1 {
		out += string(filepath.Separator)
	}

	// Remove volume name on Windows
	prefix := filepath.VolumeName(out)
	if prefix != "" {
		out = strings.TrimPrefix(out, prefix)
	}

	// Use forward slashes
	out = filepath.ToSlash(out)

	// Ensure path starts with /
	if !strings.HasPrefix(out, "/") {
		out = "/" + out
	}

	return path.Clean(out)
}
