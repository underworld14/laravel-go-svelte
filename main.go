package main

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	"app/bootstrap"
)

// public holds the public directory, including the Vite build, so the
// binary runs without the source tree. Run `npm run build` before `go build`.
//
//go:embed public
var public embed.FS

func main() {
	files, err := fs.Sub(public, "public")
	if err != nil {
		panic(err)
	}

	laravel.Run(bootstrap.Options(files))
}
