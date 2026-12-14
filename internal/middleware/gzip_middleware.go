package middleware

import (
	"compress/gzip"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// GzipMiddleware 对文本类响应做 gzip 压缩，减少首屏传输体积。
// 已压缩类型（图片/字体/视频等）与 Range 请求直接透传。
func GzipMiddleware(ctx *gin.Context) {
	if !acceptsGzip(ctx.GetHeader("Accept-Encoding")) ||
		ctx.Request.Method == http.MethodHead ||
		ctx.GetHeader("Range") != "" {
		ctx.Next()
		return
	}

	writer := &gzipResponseWriter{ResponseWriter: ctx.Writer}
	ctx.Writer = writer
	defer writer.Close()
	ctx.Next()
}

func acceptsGzip(acceptEncoding string) bool {
	for _, item := range strings.Split(acceptEncoding, ",") {
		encoding := strings.TrimSpace(item)
		if idx := strings.IndexByte(encoding, ';'); idx >= 0 {
			// 显式 q=0 表示不接受
			params := strings.ReplaceAll(encoding[idx+1:], " ", "")
			if strings.Contains(params, "q=0") && !strings.Contains(params, "q=0.") {
				continue
			}
			encoding = encoding[:idx]
		}
		if strings.EqualFold(encoding, "gzip") {
			return true
		}
	}
	return false
}

var gzipWriterPool = sync.Pool{
	New: func() any {
		writer, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed)
		return writer
	},
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	writer     *gzip.Writer
	decided    bool
	compress   bool
	statusCode int
}

func (w *gzipResponseWriter) WriteHeader(code int) {
	if w.decided {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) WriteHeaderNow() {
	if w.decided {
		w.ResponseWriter.WriteHeaderNow()
		return
	}
	w.decide(w.ResponseWriter.Status())
	w.ResponseWriter.WriteHeaderNow()
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	if !w.decided {
		w.decide(w.ResponseWriter.Status())
	}
	if !w.compress {
		return w.ResponseWriter.Write(data)
	}
	return w.writer.Write(data)
}

func (w *gzipResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// decide 根据响应状态与内容类型决定是否压缩，只会执行一次。
func (w *gzipResponseWriter) decide(status int) {
	if w.decided {
		return
	}
	w.decided = true

	if w.Header().Get("Content-Encoding") != "" {
		return
	}
	if status == http.StatusNoContent || status == http.StatusNotModified || status >= http.StatusBadRequest {
		return
	}
	if !compressibleContentType(w.Header().Get("Content-Type")) {
		return
	}

	w.compress = true
	w.Header().Del("Content-Length")
	w.Header().Set("Content-Encoding", "gzip")
	w.addVary()

	writer := gzipWriterPool.Get().(*gzip.Writer)
	writer.Reset(w.ResponseWriter)
	w.writer = writer
}

func (w *gzipResponseWriter) addVary() {
	header := w.Header()
	for _, value := range header.Values("Vary") {
		if strings.EqualFold(value, "Accept-Encoding") {
			return
		}
	}
	header.Add("Vary", "Accept-Encoding")
}

// Close 结束压缩流并回收 writer。
func (w *gzipResponseWriter) Close() {
	if w.writer == nil {
		return
	}
	_ = w.writer.Close()
	w.writer.Reset(nil)
	gzipWriterPool.Put(w.writer)
	w.writer = nil
}

func compressibleContentType(contentType string) bool {
	contentType = strings.ToLower(contentType)
	if contentType == "" {
		return false
	}
	for _, prefix := range []string{
		"text/",
		"application/json",
		"application/javascript",
		"application/xml",
		"application/xhtml+xml",
		"application/rss+xml",
		"application/atom+xml",
		"application/manifest+json",
		"application/x-ndjson",
		"image/svg+xml",
	} {
		if strings.HasPrefix(contentType, prefix) {
			return true
		}
	}
	return false
}