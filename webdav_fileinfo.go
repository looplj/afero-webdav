package webdav

import (
	"os"
	"time"
)

// FileInfo implements os.FileInfo for a file in WebDAV.
type FileInfo struct {
	modTime     time.Time
	name        string
	directory   bool
	sizeInBytes int64
}

// NewFileInfo creates file info.
func NewFileInfo(name string, directory bool, sizeInBytes int64, modTime time.Time) FileInfo {
	return FileInfo{
		name:        name,
		directory:   directory,
		sizeInBytes: sizeInBytes,
		modTime:     modTime,
	}
}

// Name provides the base name of the file.
func (fi FileInfo) Name() string {
	return fi.name
}

// Size provides the length in bytes for a file.
func (fi FileInfo) Size() int64 {
	return fi.sizeInBytes
}

// Mode provides the file mode bits.
// For a file in WebDAV this defaults to 664 for files, 755 for directories.
func (fi FileInfo) Mode() os.FileMode {
	if fi.directory {
		return 0o755
	}

	return 0o664
}

// ModTime provides the last modification time.
func (fi FileInfo) ModTime() time.Time {
	return fi.modTime
}

// IsDir provides the abbreviation for Mode().IsDir().
func (fi FileInfo) IsDir() bool {
	return fi.directory
}

// Sys provides the underlying data source (can return nil).
func (fi FileInfo) Sys() interface{} {
	return nil
}
