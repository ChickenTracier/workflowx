package handler

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPlaygroundWrapperAndScriptEscaping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/preview/workflow", PreviewWorkflow)
	for _, route := range []string{"/preview/workflow?mode=playground", "/preview/workflow?data=" + url.QueryEscape(base64.StdEncoding.EncodeToString([]byte(`{"nodes":[],"version":0.4,"text":"</script><script>alert(1)</script>"}`)))} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route, nil))
		if response.Code != http.StatusOK {
			t.Fatal(response.Body.String())
		}
		if strings.Contains(response.Body.String(), "</script><script>alert(1)") {
			t.Fatal("Workflow text escaped the JSON script container")
		}
		if strings.Contains(route, "mode=playground") && !strings.Contains(response.Body.String(), "playground=1") {
			t.Fatal("Playground mode was not forwarded")
		}
	}
}

func TestDirectImportMapAndProxyModuleIdentity(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "index.html"), []byte("<html><head></head><body></body></html>"), 0600); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.GET("/preview/*filepath", func(c *gin.Context) {
		if strings.HasPrefix(c.Param("filepath"), "/remote/") {
			PlaygroundResource(c, c.Param("filepath"))
			return
		}
		EmbeddedIndex(c, directory)
	})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/preview/?__direct=1&__backend="+url.QueryEscape("http://127.0.0.1:8188"), nil))
	if !strings.Contains(response.Body.String(), `"http://127.0.0.1:8188/scripts/":"/preview/scripts/"`) {
		t.Fatal("Direct modules would bind to a second ComfyUI app")
	}
	connection := base64.RawURLEncoding.EncodeToString([]byte("http://127.0.0.1:8188"))
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/preview/remote/"+connection+"/scripts/app.js", nil))
	if response.Code != http.StatusTemporaryRedirect || response.Header().Get("Location") != "/preview/scripts/app.js" {
		t.Fatal("Proxy module did not resolve to the shared local app")
	}
}
