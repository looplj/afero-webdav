package webdav

import (
	"bytes"
	"io"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
	"github.com/studio-b12/gowebdav"
)

func TestCompatibleAferoWebDAV(t *testing.T) {
	var (
		_ afero.Fs   = (*Fs)(nil)
		_ afero.File = (*File)(nil)
	)
}

func TestCompatibleOsFileInfo(t *testing.T) {
	var _ os.FileInfo = (*FileInfo)(nil)
}

// GetFs creates a new WebDAV filesystem for testing.
// Configure WEBDAV_URL, WEBDAV_USER, WEBDAV_PASSWORD environment variables.
func GetFs(t *testing.T) afero.Fs {
	url := os.Getenv("WEBDAV_URL")
	if url == "" {
		url = "http://localhost:6065"
	}

	user := os.Getenv("WEBDAV_USER")
	password := os.Getenv("WEBDAV_PASSWORD")

	client := gowebdav.NewClient(url, user, password)
	if err := client.Connect(); err != nil {
		t.Skipf("WebDAV server not available: %v", err)
	}

	fs := NewFsFromClient(client)

	// Create a test directory with unique name
	testDir := "/test-" + time.Now().Format("20060102-150405")
	if err := fs.MkdirAll(testDir, 0o755); err != nil {
		t.Fatal("Could not create test directory:", err)
	}

	// Return a wrapped fs that operates within the test directory
	wrappedFs := NewFs(url+testDir, user, password)

	t.Cleanup(func() {
		if err := fs.RemoveAll(testDir); err != nil {
			t.Log("Could not cleanup test directory:", err)
		}
	})

	return wrappedFs
}

func testWriteFile(t *testing.T, fs afero.Fs, name string, size int) {
	t.Logf("Working on %s with %d bytes", name, size)

	{ // First we write the file
		t.Log("  Writing file")

		reader1 := NewLimitedReader(rand.New(rand.NewSource(0)), size)

		file, errOpen := fs.OpenFile(name, os.O_WRONLY, 0o644)
		if errOpen != nil {
			t.Fatal("Could not open file:", errOpen)
		}

		if _, errWrite := io.Copy(file, reader1); errWrite != nil {
			t.Fatal("Could not write file:", errWrite)
		}

		if errClose := file.Close(); errClose != nil {
			t.Fatal("Couldn't close file", errClose)
		}
	}

	{ // Then we read the file
		t.Log("  Reading file")

		reader2 := NewLimitedReader(rand.New(rand.NewSource(0)), size)

		file, errOpen := fs.OpenFile(name, os.O_RDONLY, 0o644)
		if errOpen != nil {
			t.Fatal("Could not open file:", errOpen)
		}

		if ok, err := ReadersEqual(file, reader2); !ok || err != nil {
			t.Fatal("Could not equal reader:", err)
		}

		if errClose := file.Close(); errClose != nil {
			t.Fatal("Couldn't close file", errClose)
		}
	}
}

func TestFileWrite(t *testing.T) {
	fs := GetFs(t)
	testWriteFile(t, fs, "file-1K", 1024)
	testWriteFile(t, fs, "file-1M", 1*1024*1024)
	testWriteFile(t, fs, "file-10M", 10*1024*1024)
}

func TestFsName(t *testing.T) {
	fs := GetFs(t)
	if fs.Name() != "webdav" {
		t.Fatal("Wrong name")
	}
}

func TestFileSeekBasic(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	{ // Writing an initial file
		file, err := fs.OpenFile("file1", os.O_WRONLY, 0o644)
		req.NoError(err)

		_, err = file.WriteString("Hello world !")
		req.NoError(err)

		req.NoError(file.Close())
	}

	file, errOpen := fs.Open("file1")
	req.NoError(errOpen)

	buffer := make([]byte, 5)

	{ // Reading "world"
		pos, err := file.Seek(6, io.SeekStart)
		req.NoError(err)
		req.Equal(int64(6), pos)

		_, err = file.Read(buffer)
		req.NoError(err)
		req.Equal("world", string(buffer))
	}

	req.NoError(file.Close())
}

func TestMkdir(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	err := fs.Mkdir("testdir", 0o755)
	req.NoError(err)

	info, err := fs.Stat("testdir")
	req.NoError(err)
	req.True(info.IsDir())
}

func TestMkdirAll(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	err := fs.MkdirAll("a/b/c", 0o755)
	req.NoError(err)

	info, err := fs.Stat("a/b/c")
	req.NoError(err)
	req.True(info.IsDir())
}

func TestRemove(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	file, err := fs.Create("toremove")
	req.NoError(err)
	req.NoError(file.Close())

	err = fs.Remove("toremove")
	req.NoError(err)

	_, err = fs.Stat("toremove")
	req.Error(err)
}

func TestRemoveAll(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	err := fs.MkdirAll("dir/subdir", 0o755)
	req.NoError(err)

	file, err := fs.Create("dir/subdir/file.txt")
	req.NoError(err)
	req.NoError(file.Close())

	err = fs.RemoveAll("dir")
	req.NoError(err)

	_, err = fs.Stat("dir")
	req.Error(err)
}

func TestRename(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	file, err := fs.Create("oldname")
	req.NoError(err)
	_, err = file.WriteString("content")
	req.NoError(err)
	req.NoError(file.Close())

	err = fs.Rename("oldname", "newname")
	req.NoError(err)

	_, err = fs.Stat("oldname")
	req.Error(err)

	info, err := fs.Stat("newname")
	req.NoError(err)
	req.False(info.IsDir())
}

func TestReaddir(t *testing.T) {
	fs := GetFs(t)
	req := require.New(t)

	err := fs.Mkdir("dir1", 0o755)
	req.NoError(err)

	file, err := fs.Create("dir1/file1.txt")
	req.NoError(err)
	req.NoError(file.Close())

	file2, err := fs.Create("dir1/file2.txt")
	req.NoError(err)
	req.NoError(file2.Close())

	dir, err := fs.Open("dir1")
	req.NoError(err)

	fis, err := dir.Readdir(0)
	req.NoError(err)
	req.Len(fis, 2)
}

func TestFileInfo(t *testing.T) {
	fi := NewFileInfo("name", false, 1024, time.Now())
	require.Nil(t, fi.Sys())
	require.Equal(t, "name", fi.Name())
	require.Equal(t, int64(1024), fi.Size())
	require.False(t, fi.IsDir())
	require.Equal(t, os.FileMode(0o664), fi.Mode())
}

func TestFileInfoDir(t *testing.T) {
	fi := NewFileInfo("dirname", true, 0, time.Now())
	require.True(t, fi.IsDir())
	require.Equal(t, os.FileMode(0o755), fi.Mode())
}

// ReadersEqual compares two readers for equality.
func ReadersEqual(r1, r2 io.Reader) (bool, error) {
	const chunkSize = 8 * 1024 // 8 KB

	buf1 := make([]byte, chunkSize)
	buf2 := make([]byte, chunkSize)

	for {
		n1, err1 := io.ReadFull(r1, buf1)
		n2, err2 := io.ReadFull(r2, buf2)

		if err1 != nil && err1 != io.EOF && err1 != io.ErrUnexpectedEOF {
			return false, err1
		}

		if err2 != nil && err2 != io.EOF && err2 != io.ErrUnexpectedEOF {
			return false, err2
		}

		if (err1 != nil) != (err2 != nil) || !bytes.Equal(buf1[0:n1], buf2[0:n2]) {
			return false, nil
		}

		if err1 != nil {
			return true, nil
		}
	}
}

// LimitedReader is a reader that limits the number of bytes read.
type LimitedReader struct {
	reader io.Reader
	size   int
	offset int
}

// NewLimitedReader creates a new LimitedReader.
func NewLimitedReader(reader io.Reader, limit int) *LimitedReader {
	return &LimitedReader{
		reader: reader,
		size:   limit,
	}
}

func (r *LimitedReader) Read(buffer []byte) (int, error) {
	maxRead := r.size - r.offset

	if maxRead == 0 {
		return 0, io.EOF
	} else if maxRead < len(buffer) {
		buffer = buffer[0:maxRead]
	}

	read, err := r.reader.Read(buffer)
	if err == nil {
		r.offset += read
	}

	return read, err
}

func TestSanitizePath(t *testing.T) {
	cases := []struct {
		name     string
		value    string
		expected string
	}{
		{
			name:     "empty",
			value:    "",
			expected: "/",
		},
		{
			name:     "root",
			value:    "/",
			expected: "/",
		},
		{
			name:     "simple path",
			value:    "path/to/file",
			expected: "/path/to/file",
		},
		{
			name:     "path with leading slash",
			value:    "/path/to/file",
			expected: "/path/to/file",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, sanitizePath(tc.value))
		})
	}
}
