package frontend

import (
	"embed"
	"html/template"
)

// FS Embed all templates in this folder.
//
//go:embed templates/*.tmpl
var FS embed.FS

// BuildTemplate parses the embedded HTML templates.
func BuildTemplate() (*template.Template, error) {
	return template.New("index.tmpl").ParseFS(FS, "templates/*.tmpl")
}
