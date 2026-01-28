package webdav

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/spf13/afero"
)

// File represents a file in WebDAV.
type File struct {
	fs               *Fs
	name             string
	cachedInfo       os.FileInfo
	streamRead       io.ReadCloser
	streamReadOffset int64
	streamWrite      *bytes.Buffer
	readdirOffset    int
}

// NewFile initializes a File object.
func NewFile(fs *Fs, name string) *File {
	return &File{
		fs:   fs,
		name: name,
	}
}

// Name returns the filename.
func (f *File) Name() string { return f.name }

// Readdir reads the contents of the directory associated with file.
func (f *File) Readdir(n int) ([]os.FileInfo, error) {
	files, err := f.fs.client.ReadDir(f.name)
	if err != nil {
		return nil, err
	}

	// Handle pagination
	if f.readdirOffset >= len(files) {
		return nil, io.EOF
	}

	if n <= 0 {
		// Return all remaining entries
		result := make([]os.FileInfo, 0, len(files)-f.readdirOffset)
		for i := f.readdirOffset; i < len(files); i++ {
			fi := files[i]
			result = append(result, NewFileInfo(fi.Name(), fi.IsDir(), fi.Size(), fi.ModTime()))
		}
		f.readdirOffset = len(files)
		return result, nil
	}

	// Return at most n entries
	end := f.readdirOffset + n
	if end > len(files) {
		end = len(files)
	}

	result := make([]os.FileInfo, 0, end-f.readdirOffset)
	for i := f.readdirOffset; i < end; i++ {
		fi := files[i]
		result = append(result, NewFileInfo(fi.Name(), fi.IsDir(), fi.Size(), fi.ModTime()))
	}
	f.readdirOffset = end

	if f.readdirOffset >= len(files) && len(result) == 0 {
		return nil, io.EOF
	}

	return result, nil
}

// Readdirnames reads and returns a slice of names from the directory f.
func (f *File) Readdirnames(n int) ([]string, error) {
	fi, err := f.Readdir(n)
	if err != nil {
		return nil, err
	}

	names := make([]string, len(fi))
	for i, info := range fi {
		_, names[i] = path.Split(info.Name())
	}

	return names, nil
}

// Stat returns the FileInfo structure describing file.
func (f *File) Stat() (os.FileInfo, error) {
	info, err := f.fs.Stat(f.Name())
	if err == nil {
		f.cachedInfo = info
	}

	return info, err
}

// Sync flushes the file to the WebDAV server.
func (f *File) Sync() error {
	return nil
}

// Truncate changes the size of the file.
func (f *File) Truncate(int64) error {
	return ErrNotImplemented
}

// WriteString is like Write, but writes the contents of string s.
func (f *File) WriteString(s string) (int, error) {
	return f.Write([]byte(s))
}

// Close closes the File.
func (f *File) Close() error {
	// Closing a reading stream
	if f.streamRead != nil {
		defer func() {
			f.streamRead = nil
		}()

		return f.streamRead.Close()
	}

	// Closing a writing stream - flush to server
	if f.streamWrite != nil {
		defer func() {
			f.streamWrite = nil
		}()

		return f.fs.client.Write(f.name, f.streamWrite.Bytes(), 0o644)
	}

	return nil
}

// Read reads up to len(b) bytes from the File.
func (f *File) Read(p []byte) (int, error) {
	if f.streamRead == nil {
		return 0, io.EOF
	}

	n, err := f.streamRead.Read(p)
	if err == nil {
		f.streamReadOffset += int64(n)
	}

	return n, err
}

// ReadAt reads len(p) bytes from the file starting at byte offset off.
func (f *File) ReadAt(p []byte, off int64) (n int, err error) {
	_, err = f.Seek(off, io.SeekStart)
	if err != nil {
		return n, err
	}

	n, err = f.Read(p)

	return n, err
}

// Seek sets the offset for the next Read or Write on file.
func (f *File) Seek(offset int64, whence int) (int64, error) {
	// Write seek is not supported
	if f.streamWrite != nil {
		return 0, ErrNotSupported
	}

	// Read seek
	if f.streamRead != nil {
		return f.seekRead(offset, whence)
	}

	return 0, afero.ErrFileClosed
}

func (f *File) seekRead(offset int64, whence int) (int64, error) {
	startByte := int64(0)

	switch whence {
	case io.SeekStart:
		startByte = offset
	case io.SeekCurrent:
		startByte = f.streamReadOffset + offset
	case io.SeekEnd:
		if f.cachedInfo == nil {
			return 0, errors.New("file info not available for SeekEnd")
		}
		startByte = f.cachedInfo.Size() - offset
	}

	if err := f.streamRead.Close(); err != nil {
		return 0, fmt.Errorf("couldn't close previous stream: %w", err)
	}

	f.streamRead = nil

	if startByte < 0 {
		return startByte, ErrInvalidSeek
	}

	return startByte, f.openReadStream(startByte)
}

// Write writes len(b) bytes to the File.
func (f *File) Write(p []byte) (int, error) {
	if f.streamWrite == nil {
		return 0, afero.ErrFileClosed
	}

	return f.streamWrite.Write(p)
}

// WriteAt writes len(p) bytes to the file starting at byte offset off.
func (f *File) WriteAt(p []byte, off int64) (n int, err error) {
	_, err = f.Seek(off, 0)
	if err != nil {
		return n, err
	}

	n, err = f.Write(p)

	return n, err
}

func (f *File) openWriteStream() error {
	if f.streamWrite != nil {
		return ErrAlreadyOpened
	}

	f.streamWrite = &bytes.Buffer{}
	return nil
}

func (f *File) openReadStream(startAt int64) error {
	if f.streamRead != nil {
		return ErrAlreadyOpened
	}

	var (
		reader io.ReadCloser
		err    error
	)

	if startAt > 0 {
		if f.cachedInfo == nil {
			return errors.New("file info not available for range read")
		}
		length := f.cachedInfo.Size() - startAt
		reader, err = f.fs.client.ReadStreamRange(f.name, startAt, length)
	} else {
		reader, err = f.fs.client.ReadStream(f.name)
	}

	if err != nil {
		return err
	}

	f.streamReadOffset = startAt
	f.streamRead = reader

	return nil
}
