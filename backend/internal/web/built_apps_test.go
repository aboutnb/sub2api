//go:build embed

package web

import (
	"golang.org/x/image/font/opentype"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Check the real embedded artifact, not the synthetic filesystem used by routing tests.
func TestBuiltEmbeddedApplications(t *testing.T) {
	data, err := ReadStatusCardFont()
	require.NoError(t, err)
	_, err = opentype.Parse(data)
	require.NoError(t, err)
	dist, err := fs.Sub(frontendFS, "dist")
	require.NoError(t, err)
	server := &FrontendServer{distFS: dist, fileServer: http.FileServer(http.FS(dist))}
	router := gin.New()
	router.Use(server.Middleware())
	for _, app := range []string{"image-studio-app", "infinite-canvas-app"} {
		t.Run(app, func(t *testing.T) {
			entry, err := fs.ReadFile(dist, app+"/index.html")
			require.NoError(t, err, "build all frontends before embedding the backend")
			require.Contains(t, string(entry), "<script")
			assets, err := fs.ReadDir(dist, app+"/assets")
			require.NoError(t, err)
			require.NotEmpty(t, assets)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/"+app+"/", nil))
			require.Equal(t, http.StatusOK, response.Code)
			require.Equal(t, string(entry), response.Body.String())
		})
	}
}
