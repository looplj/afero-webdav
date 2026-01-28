package main

import (
	"flag"
	"io"
	"log"
	"os"

	webdavfs "github.com/looplj/afero-webdav"
)

var (
	url      = "http://localhost:8080"
	user     = ""
	password = ""
	key      = "/file.txt"
	output   = "-"
)

func main() {
	log.SetOutput(os.Stderr)

	flag.StringVar(&url, "url", url, "WebDAV server URL")
	flag.StringVar(&user, "user", user, "WebDAV username")
	flag.StringVar(&password, "password", password, "WebDAV password")
	flag.StringVar(&key, "key", key, "File path on WebDAV server")
	flag.StringVar(&output, "output", output, "Output file, \"-\" for stdout")
	flag.Parse()

	// Initialize the file system
	fs := webdavfs.NewFs(url, user, password)

	log.Printf("Copying %s%s to %s", url, key, output)

	// And do your thing
	src, err := fs.Open(key)
	if err != nil {
		log.Fatalf("unable to open file, %v", err)
	}
	defer src.Close()

	var out = os.Stdout
	if output != "-" {
		file, err := os.Create(output)
		if err != nil {
			log.Printf("unable to create output file, %v", err)
			return
		}
		defer file.Close()
		out = file
	}

	n, err := io.Copy(out, src)
	if err != nil {
		log.Printf("unable to copy file, %v", err)
		return
	}
	log.Printf("copied %d bytes", n)
}
