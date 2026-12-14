package ginx

import (
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

type noDirFS struct {
	fs http.FileSystem
}

type DirOptions struct {
	ShowList  bool
	SPA       bool
	IndexName string
	// IndexTransform 可选：返回前对 index.html 内容做一次改写（例如注入站点语言）
	IndexTransform func(body []byte) []byte
}

type SPAOptions struct {
	Root             string
	EmbeddedFS       fs.FS
	EmbeddedRoot     string
	DirOptions       DirOptions
	NotFoundPrefixes []string
	NotFoundHandler  gin.HandlerFunc
}

func StaticFiles(root string) http.FileSystem {
	return noDirFS{fs: http.Dir(root)}
}

func (n noDirFS) Open(name string) (http.File, error) {
	file, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	if info.IsDir() {
		_ = file.Close()
		return nil, os.ErrNotExist
	}
	return file, nil
}

func HandleSPA(engine *gin.Engine, options SPAOptions) gin.HandlerFunc {
	handler := NewSPAHandler(options.Root, options.EmbeddedFS, options.EmbeddedRoot, options.DirOptions)
	engine.GET("/", handler)
	engine.HEAD("/", handler)
	engine.NoRoute(func(ctx *gin.Context) {
		for _, prefix := range options.NotFoundPrefixes {
			if strings.HasPrefix(ctx.Request.URL.Path, prefix) {
				if options.NotFoundHandler != nil {
					options.NotFoundHandler(ctx)
					return
				}
				ctx.AbortWithStatus(http.StatusNotFound)
				return
			}
		}
		handler(ctx)
	})
	return handler
}

func NewSPAHandler(root string, embeddedFS fs.FS, embeddedRoot string, options DirOptions) gin.HandlerFunc {
	if _, err := os.Stat(path.Join(root, options.IndexName)); err == nil {
		return DirHandler(http.Dir(root), options)
	}

	spaFS, err := fs.Sub(embeddedFS, embeddedRoot)
	if err != nil {
		slog.Error("failed to load embedded SPA files", slog.Any("err", err))
		return func(ctx *gin.Context) {
			ctx.AbortWithStatus(http.StatusInternalServerError)
		}
	}
	return DirHandler(http.FS(spaFS), options)
}

func DirHandler(fileSystem http.FileSystem, options DirOptions) gin.HandlerFunc {
	var routePatterns []*regexp.Regexp
	if options.SPA {
		if manifest, err := fileSystem.Open("/.route-patterns.json"); err == nil {
			var patterns []string
			if json.NewDecoder(manifest).Decode(&patterns) == nil {
				for _, pattern := range patterns {
					if compiled, err := regexp.Compile(pattern); err == nil {
						routePatterns = append(routePatterns, compiled)
					}
				}
			}
			_ = manifest.Close()
		}
	}
	return func(ctx *gin.Context) {
		name := path.Clean(ctx.Request.URL.Path)
		if name == "." || name == "/" {
			name = "/" + options.IndexName
		}

		file, err := fileSystem.Open(name)
		if err == nil {
			defer file.Close()
			info, err := file.Stat()
			if err != nil {
				ctx.AbortWithStatus(http.StatusInternalServerError)
				return
			}
			if info.IsDir() {
				if options.IndexName != "" {
					indexName := path.Join(name, options.IndexName)
					indexFile, err := fileSystem.Open(indexName)
					if err == nil {
						defer indexFile.Close()
						indexInfo, statErr := indexFile.Stat()
						if statErr != nil {
							ctx.AbortWithStatus(http.StatusInternalServerError)
							return
						}
						if !indexInfo.IsDir() {
							serveIndex(ctx, indexName, indexFile, indexInfo, options.IndexTransform)
							return
						}
					}
					if err != nil && !os.IsNotExist(err) {
						ctx.AbortWithStatus(http.StatusInternalServerError)
						return
					}
				}
				if !options.ShowList {
					ctx.AbortWithStatus(http.StatusNotFound)
					return
				}
			} else {
				if isTransformableIndex(name, options) {
					serveIndex(ctx, name, file, info, options.IndexTransform)
				} else {
					serveFile(ctx, name, file, info)
				}
				return
			}
		} else if !os.IsNotExist(err) {
			ctx.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		if options.SPA && options.IndexName != "" && !strings.HasPrefix(name, "/assets/") && !strings.HasPrefix(name, "/images/") && !strings.HasPrefix(name, "/fonts/") && (path.Ext(name) == "" || len(routePatterns) > 0) {
			indexName := "/" + options.IndexName
			indexFile, err := fileSystem.Open(indexName)
			if err != nil {
				if os.IsNotExist(err) {
					ctx.AbortWithStatus(http.StatusNotFound)
					return
				}
				ctx.AbortWithStatus(http.StatusInternalServerError)
				return
			}
			defer indexFile.Close()
			indexInfo, err := indexFile.Stat()
			if err != nil {
				ctx.AbortWithStatus(http.StatusInternalServerError)
				return
			}
			if len(routePatterns) > 0 {
				matched := false
				for _, pattern := range routePatterns {
					if pattern.MatchString(name) {
						matched = true
						break
					}
				}
				if !matched {
					body, err := io.ReadAll(indexFile)
					if err != nil {
						ctx.AbortWithStatus(http.StatusInternalServerError)
						return
					}
					// 404 也要返回改写后的入口 HTML：它同样是"首屏"，
					// 直接吐原始 index.html 会让标签页闪出构建期的默认标题。
					if options.IndexTransform != nil {
						body = options.IndexTransform(body)
					}
					ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
					if ctx.Request.Method == http.MethodHead {
						ctx.Status(http.StatusNotFound)
						ctx.Writer.WriteHeaderNow()
						return
					}
					ctx.Data(http.StatusNotFound, "text/html; charset=utf-8", body)
					return
				}
			}
			serveIndex(ctx, indexName, indexFile, indexInfo, options.IndexTransform)
			return
		}

		ctx.AbortWithStatus(http.StatusNotFound)
	}
}

func serveFile(ctx *gin.Context, name string, file http.File, info os.FileInfo) {
	setStaticCacheHeader(ctx, name)
	http.ServeContent(ctx.Writer, ctx.Request, name, info.ModTime(), file)
}

// setStaticCacheHeader 设置静态资源缓存策略：
// assets 目录下的文件名带内容哈希，可长期强缓存；其余静态资源使用较短缓存。
func setStaticCacheHeader(ctx *gin.Context, name string) {
	if strings.HasPrefix(path.Clean(name), "/assets/") {
		ctx.Header("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	ctx.Header("Cache-Control", "public, max-age=604800")
}

// isTransformableIndex 判断当前请求是否命中需要改写的 SPA 入口文件
func isTransformableIndex(name string, options DirOptions) bool {
	return options.IndexTransform != nil && options.IndexName != "" && path.Base(name) == options.IndexName
}

// serveIndex 输出 SPA 入口 HTML，支持按需改写内容（改写后不缓存，避免语言切换后仍拿到旧壳）
func serveIndex(ctx *gin.Context, name string, file http.File, info os.FileInfo, transform func([]byte) []byte) {
	if transform == nil {
		// 未启用改写时入口页同样不允许缓存，避免前端发版后仍拿到旧壳
		ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		http.ServeContent(ctx.Writer, ctx.Request, name, info.ModTime(), file)
		return
	}
	body, err := io.ReadAll(file)
	if err != nil {
		ctx.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	body = transform(body)
	ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	ctx.Header("Pragma", "no-cache")
	if ctx.Request.Method == http.MethodHead {
		ctx.Status(http.StatusOK)
		ctx.Writer.WriteHeaderNow()
		return
	}
	ctx.Data(http.StatusOK, "text/html; charset=utf-8", body)
}
