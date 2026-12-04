package templates

import "embed"

//go:embed *.html *.css
var Files embed.FS
