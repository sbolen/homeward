// Command fakeamazon runs a synthetic Amazon Photos API for local development
// and UI demos. It is not part of the production Homeward binary.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/sbolen/homeward/internal/fakeamazon"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8788", "address for the fake Amazon API")
	count := flag.Int("count", 164, "number of synthetic media files")
	chunkDelay := flag.Duration("chunk-delay", 0, "delay between 64 KiB download chunks (useful for testing pause)")
	noMD5Every := flag.Int("no-md5-every", 0, "omit the remote MD5 digest for every Nth file (0 keeps all digests)")
	metadata := flag.Bool("metadata", true, "include synthetic folders, albums, descriptions, and favorites")
	flag.Parse()

	srv := fakeamazon.New(fakeamazon.Options{Count: *count, ChunkDelay: *chunkDelay, NoMD5Every: *noMD5Every, WithMetadata: *metadata})
	log.Printf("fake Amazon Photos API listening on http://%s", *addr)
	log.Printf("demo session cookies: session-id=demo; ubid-main=demo; at-main=demo")
	server := &http.Server{Addr: *addr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
