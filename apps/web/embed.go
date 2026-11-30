package web

import (
	"embed"
	"io/fs"
	"testing/fstest"
)

//go:embed all:dist
var distFS embed.FS

const fallbackIndexHTML = `<!doctype html>
<html lang="zh-CN">
<head><meta charset="utf-8"><title>Kiosk v2</title></head>
<body><div id="app"></div></body>
</html>`

// DistFS returns the embedded static web assets rooted at dist/, falling back to
// a minimal shell document when apps/web/dist has not been built yet (e.g. pure Go tests).
func DistFS() (fs.FS, error) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil, err
	}
	if _, statErr := fs.Stat(sub, "index.html"); statErr != nil {
		return fstest.MapFS{
			"index.html": &fstest.MapFile{Data: []byte(fallbackIndexHTML)},
		}, nil
	}
	return sub, nil
}
