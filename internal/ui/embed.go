// Package ui carries the built frontend into the binary. The Vite build writes
// into dist/, so the frontend build must run before `go build`.
package ui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func FS() (fs.FS, error) {
	return fs.Sub(dist, "dist")
}
