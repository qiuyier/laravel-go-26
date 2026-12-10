package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var templates embed.FS

var Views, _ = fs.Sub(templates, "views")
