package frontend

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStaticFiles_DirectoriesAreNotListed(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "css"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "css", "theme.css"), []byte("body{}"), 0o644))

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{"file", "/css/theme.css", http.StatusOK},
		{"missing file", "/css/missing.css", http.StatusNotFound},
		{"root directory", "/", http.StatusNotFound},
		{"subdirectory", "/css/", http.StatusNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			staticFiles(dir).ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))

			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}
