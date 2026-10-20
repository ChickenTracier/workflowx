package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func EmbeddedIndex(c *gin.Context, directory string) bool {
	if c.Query("__direct") != "1" || c.Query("__backend") == "" {
		return false
	}
	backend, err := url.Parse(c.Query("__backend"))
	if err != nil || (backend.Scheme != "http" && backend.Scheme != "https") || backend.Host == "" || backend.User != nil {
		c.Status(http.StatusBadRequest)
		return true
	}
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return true
	}
	base := strings.TrimRight(backend.String(), "/")
	imports, _ := json.Marshal(map[string]any{"imports": map[string]string{
		base + "/scripts/": "/preview/scripts/",
		base + "/lib/":     "/preview/lib/",
	}})
	html := strings.Replace(string(page), "<head>", `<head><script type="importmap">`+string(imports)+`</script>`, 1)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	return true
}

func PlaygroundResource(c *gin.Context, file string) {
	parts := strings.SplitN(strings.TrimPrefix(file, "/remote/"), "/", 2)
	if len(parts) != 2 {
		c.Status(http.StatusBadRequest)
		return
	}
	decoded, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	backend, err := url.Parse(string(decoded))
	if err != nil || (backend.Scheme != "http" && backend.Scheme != "https") || backend.Host == "" || backend.User != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	resource := "/" + parts[1]
	for _, prefix := range []string{"/scripts/", "/assets/", "/lib/"} {
		if strings.HasPrefix(resource, prefix) {
			c.Redirect(http.StatusTemporaryRedirect, "/preview"+resource)
			return
		}
	}
	if !strings.HasPrefix(resource, "/extensions/") {
		c.Status(http.StatusNotFound)
		return
	}
	c.Request.Header.Set("X-Preview-Backend", backend.String())
	c.Request.URL.Path = "/preview" + resource
	c.Request.URL.RawPath = ""
	ProxyToBackend(c)
}
