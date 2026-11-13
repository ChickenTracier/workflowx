package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"wf-server/internal/handler"

	"github.com/gin-gonic/gin"
)

func TestPreviewBackendRequested(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name   string
		target string
		header string
		want   bool
	}{
		{name: "header", target: "/preview/api/view", header: "http://127.0.0.1:8188", want: true},
		{name: "media query", target: "/preview/api/view?__backend=http%3A%2F%2F127.0.0.1%3A8188", want: true},
		{name: "websocket query", target: "/preview/ws?__backend=http%3A%2F%2F127.0.0.1%3A8188", want: true},
		{name: "document query", target: "/preview/?playground=1&__backend=http%3A%2F%2F127.0.0.1%3A8188", want: false},
		{name: "none", target: "/preview/api/view", want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, _ := gin.CreateTestContext(httptest.NewRecorder())
			context.Request = httptest.NewRequest(http.MethodGet, test.target, nil)
			if test.header != "" {
				context.Request.Header.Set("X-Preview-Backend", test.header)
			}
			if got := previewBackendRequested(context); got != test.want {
				t.Fatalf("previewBackendRequested() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPreviewQueryBackendIsProxied(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Any("/preview/*filepath", func(c *gin.Context) {
		if previewBackendRequested(c) {
			handler.ProxyToBackend(c)
			return
		}
		c.Status(http.StatusNoContent)
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	encoded := url.QueryEscape(backend.URL)
	for _, target := range []string{
		"/preview/api/view?filename=a.png&__backend=" + encoded,
		"/preview/ws?__backend=" + encoded,
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, target, nil).WithContext(ctx)
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", target, response.Code, http.StatusOK)
		}
	}
	mu.Lock()
	gotPaths := append([]string(nil), paths...)
	mu.Unlock()
	if len(gotPaths) != 2 || gotPaths[0] != "/api/view" || gotPaths[1] != "/ws" {
		t.Fatalf("Proxied paths = %#v", gotPaths)
	}

	for _, target := range []string{
		"/preview/api/view?filename=a.png",
		"/preview/?playground=1&__backend=" + encoded,
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, target, nil).WithContext(ctx)
		router.ServeHTTP(response, request)
		if response.Code != http.StatusNoContent {
			t.Fatalf("%s status = %d, want %d", target, response.Code, http.StatusNoContent)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(paths) != 2 {
		t.Fatalf("Non-API requests were proxied: %#v", paths)
	}
}
