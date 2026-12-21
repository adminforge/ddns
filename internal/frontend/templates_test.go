package frontend

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildTemplate(t *testing.T) {
	tmpl, err := BuildTemplate()
	assert.NoError(t, err)
	assert.NotNil(t, tmpl)

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, "index.tmpl", map[string]interface{}{
		"domain":     ".example.org",
		"expiration": 90,
	})
	assert.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, ".example.org")
	assert.Contains(t, output, "90 days")
	assert.Contains(t, output, "Dynamic DNS Service")
}
