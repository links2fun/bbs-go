package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newGzipTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	app := gin.New()
	app.Use(GzipMiddleware)
	app.GET("/text", func(ctx *gin.Context) {
		ctx.Header("Content-Type", "application/javascript; charset=utf-8")
		ctx.String(http.StatusOK, strings.Repeat("console.log('bbs-go');", 200))
	})
	app.GET("/image", func(ctx *gin.Context) {
		ctx.Header("Content-Type", "image/png")
		ctx.Data(http.StatusOK, "image/png", []byte{0x89, 0x50, 0x4e, 0x47})
	})
	return app
}

func TestGzipMiddlewareCompressesTextResponse(t *testing.T) {
	app := newGzipTestRouter()

	request := httptest.NewRequest(http.MethodGet, "/text", nil)
	request.Header.Set("Accept-Encoding", "gzip, deflate, br")
	recorder := httptest.NewRecorder()
	app.ServeHTTP(recorder, request)

	if encoding := recorder.Header().Get("Content-Encoding"); encoding != "gzip" {
		t.Fatalf("content-encoding=%q want gzip", encoding)
	}
	if vary := recorder.Header().Get("Vary"); !strings.Contains(vary, "Accept-Encoding") {
		t.Fatalf("vary=%q want Accept-Encoding", vary)
	}

	reader, err := gzip.NewReader(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(body), "console.log('bbs-go');") {
		t.Fatalf("unexpected body: %q", string(body)[:40])
	}
}

func TestGzipMiddlewareSkipsClientWithoutGzip(t *testing.T) {
	app := newGzipTestRouter()

	recorder := httptest.NewRecorder()
	app.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/text", nil))

	if encoding := recorder.Header().Get("Content-Encoding"); encoding != "" {
		t.Fatalf("content-encoding=%q want empty", encoding)
	}
	if !strings.Contains(recorder.Body.String(), "console.log") {
		t.Fatal("body should be plain text")
	}
}

func TestGzipMiddlewareKeepsBinaryResponse(t *testing.T) {
	app := newGzipTestRouter()

	request := httptest.NewRequest(http.MethodGet, "/image", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()
	app.ServeHTTP(recorder, request)

	if encoding := recorder.Header().Get("Content-Encoding"); encoding != "" {
		t.Fatalf("content-encoding=%q want empty for image", encoding)
	}
}

func TestGzipMiddlewareSkipsHeadRequest(t *testing.T) {
	app := newGzipTestRouter()

	request := httptest.NewRequest(http.MethodHead, "/text", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()
	app.ServeHTTP(recorder, request)

	if encoding := recorder.Header().Get("Content-Encoding"); encoding != "" {
		t.Fatalf("content-encoding=%q want empty for HEAD", encoding)
	}
}