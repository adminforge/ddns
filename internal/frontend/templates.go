package frontend

import (
	"embed"
	"html/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

// buildTemplate parses the embedded HTML templates.
func buildTemplate() (*template.Template, error) {
	return template.New("index.tmpl").ParseFS(templateFS, "templates/*.tmpl")
}
