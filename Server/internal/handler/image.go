package handler

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type ImageHandler struct {
	cacheDir    string
	enableCache bool
	mu          sync.RWMutex
	client      *http.Client
}

func NewImageHandler(cacheDir, proxyURL string, enableCache, enableProxy bool) *ImageHandler {
	if cacheDir == "" {
		cacheDir = "./civitai_images"
	}
	os.MkdirAll(cacheDir, 0755)

	transport := &http.Transport{}
	if enableProxy && proxyURL != "" {
		if u, err := url.Parse(proxyURL); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}

	return &ImageHandler{
		cacheDir:    cacheDir,
		enableCache: enableCache,
		client: &http.Client{
			Transport: transport,
			Timeout:   30 * time.Second,
		},
	}
}

func (h *ImageHandler) ReloadProxyURL(proxyURL string, enableProxy bool) {
	transport := &http.Transport{}
	if enableProxy && proxyURL != "" {
		if u, err := url.Parse(proxyURL); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}

	h.mu.Lock()
	old := h.client.Transport
	h.client.Transport = transport
	h.mu.Unlock()

	if oldTransport, ok := old.(*http.Transport); ok {
		oldTransport.CloseIdleConnections()
	}
}

func (h *ImageHandler) ProxyCivitai(c *gin.Context) {
	rawURL := c.Query("url")
	if rawURL == "" {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, "missing url parameter")
		return
	}

	if !strings.HasPrefix(rawURL, "http") {
		rawQS := c.Request.URL.RawQuery
		if idx := strings.Index(rawQS, "url="); idx != -1 {
			decoded, err := url.QueryUnescape(rawQS[idx+4:])
			if err == nil {
				rawURL = decoded
			}
		}
	}

	cacheKey := fmt.Sprintf("%x", md5.Sum([]byte(rawURL)))

	ext := ".jpg"
	cleanURL := strings.SplitN(rawURL, "?", 2)[0]
	if idx := strings.LastIndex(cleanURL, "."); idx != -1 {
		e := strings.ToLower(cleanURL[idx:])
		if e == ".png" || e == ".webp" || e == ".jpeg" || e == ".jpg" || e == ".gif" {
			ext = e
		}
	}
	cachePath := filepath.Join(h.cacheDir, cacheKey+ext)

	if h.enableCache {
		if _, err := os.Stat(cachePath); err == nil {
			contentType := contentTypeForExt(ext)
			c.Header("Content-Type", contentType)
			c.Header("Cache-Control", "public, max-age=86400")
			c.File(cachePath)
			return
		}
	}

	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, "create request failed")
		return
	}
	req.Header.Set("User-Agent", "WF-Server/1.0")

	h.mu.RLock()
	resp, err := h.client.Do(req)
	h.mu.RUnlock()
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, "fetch image failed")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal,
			fmt.Sprintf("upstream returned %d", resp.StatusCode))
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal, "read image failed")
		return
	}

	if h.enableCache {
		tmpPath := cachePath + ".tmp"
		f, err := os.Create(tmpPath)
		if err == nil {
			if _, err := f.Write(body); err != nil {
				f.Close()
				os.Remove(tmpPath)
			} else {
				f.Close()
				os.Rename(tmpPath, cachePath)
			}
		}
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = contentTypeForExt(ext)
	}
	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, contentType, body)
}

func contentTypeForExt(ext string) string {
	switch ext {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".jpeg", ".jpg":
		return "image/jpeg"
	default:
		return "image/jpeg"
	}
}
