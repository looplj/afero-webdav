# WebDAV Backend for Afero

[![Go Report Card](https://goreportcard.com/badge/github.com/looplj/afero-webdav)](https://goreportcard.com/report/github.com/looplj/afero-webdav)
[![GoDoc](https://godoc.org/github.com/looplj/afero-webdav?status.svg)](https://godoc.org/github.com/looplj/afero-webdav)

## About

It provides an [afero filesystem](https://github.com/spf13/afero/) implementation of a [WebDAV](https://en.wikipedia.org/wiki/WebDAV) backend.

This implementation uses [gowebdav](https://github.com/studio-b12/gowebdav) as the underlying WebDAV client library.

We are open to any improvement through issues or pull-request that might lead to a better implementation or even better testing.

## Known limitations

- File appending / seeking for write is not supported
- Chtimes is not supported
- Chmod support is very limited (WebDAV doesn't have standard permission model)

## How to use

Note: Errors handling is skipped for brevity but a complete example is provided in the [`example` folder](./example/main.go)

```golang
package main

import (
	"io"
	"log"
	"os"

	webdavfs "github.com/looplj/afero-webdav"
)

var (
	url      = "http://localhost:6065/dav"
	user     = "admin"
	password = "admin"
	key      = "/path/to/file.txt"
)

func main() {
	// Initialize the file system
	fs := webdavfs.NewFs(url, user, password)

	// And do your thing
	src, _ := fs.Open(key)
	defer src.Close()

	var out = os.Stdout
	n, _ := io.Copy(out, src)

	log.Printf("copied %d bytes", n)
}
```

## Development

The project uses [`Taskfile`](https://taskfile.dev/#/) to orchestrate the local development flow.

```sh
go install github.com/go-task/task/v3/cmd/task@latest
```

Install `task`, and then use

```sh
# see the available dev tasks
task --list
```

To run the test suite (requires a WebDAV server running):

```sh
# Start WebDAV server
docker-compose -f contrib/docker/docker-compose.yml up -d

# Run tests
task test
```

To run the example code:

```sh
task run-example -- --help
```

## Thanks

This project is based on [contiamo/afero-s3](https://github.com/contiamo/afero-s3) and adapted for WebDAV.
