package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAvailable_UntilRegistered(t *testing.T) {
	assert.True(t, available(t, "office"))

	register(t, "office")

	assert.False(t, available(t, "office"))
}

func available(t *testing.T, hostname string) bool {
	t.Helper()
	resp := get(t, "/available/"+hostname, nil)
	defer func() {
		_ = resp.Body.Close()
	}()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Available bool `json:"available"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return body.Available
}
