package static

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist
var StaticFiles embed.FS

// GetStaticFS 返回静态文件系统
func GetStaticFS() http.FileSystem {
	sub, err := fs.Sub(StaticFiles, "dist")
	if err != nil {
		panic(err)
	}
	return http.FS(sub)
}
