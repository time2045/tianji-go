package server

import (
	"compress/gzip"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
)

// withRecovery 全局 Panic 恢复中间件，确保任何极端异常绝不打崩服务进程
func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[PANIC RECOVERED] %s %s: %v\n%s", r.Method, r.URL.Path, rec, string(debug.Stack()))
				if w.Header().Get("Content-Type") == "" {
					writeError(w, http.StatusInternalServerError, "服务开小差了，请稍后重试")
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// withSecurityAndLimit 添加基础安全响应头并限制非 GET 请求体最大 256KB（防恶意大包打爆内存）
func withSecurityAndLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			r.Body = http.MaxBytesReader(w, r.Body, 256<<10) // 256 KB
		}
		next.ServeHTTP(w, r)
	})
}

// lazyGzipWriter 仅在非 204/304 且实际写入响应体时才启用 Gzip，避免 304 Not Modified 写入空压缩尾导致解码异常
type lazyGzipWriter struct {
	http.ResponseWriter
	gz          *gzip.Writer
	statusCode  int
	wroteHeader bool
	skipGzip    bool
}

func (g *lazyGzipWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.statusCode = code
	g.wroteHeader = true
	if code == http.StatusNoContent || code == http.StatusNotModified || code < 200 {
		g.skipGzip = true
		g.ResponseWriter.WriteHeader(code)
		return
	}
	ct := strings.ToLower(g.Header().Get("Content-Type"))
	if strings.HasPrefix(ct, "image/") || strings.HasPrefix(ct, "text/event-stream") {
		g.skipGzip = true
		g.ResponseWriter.WriteHeader(code)
		return
	}
	g.Header().Add("Vary", "Accept-Encoding")
	g.Header().Set("Content-Encoding", "gzip")
	g.Header().Del("Content-Length")
	g.ResponseWriter.WriteHeader(code)
}

func (g *lazyGzipWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(b))
		}
		g.WriteHeader(http.StatusOK)
	}
	if g.skipGzip {
		return g.ResponseWriter.Write(b)
	}
	if g.gz == nil {
		gz, err := gzip.NewWriterLevel(g.ResponseWriter, gzip.BestSpeed)
		if err != nil {
			g.skipGzip = true
			return g.ResponseWriter.Write(b)
		}
		g.gz = gz
	}
	return g.gz.Write(b)
}

func (g *lazyGzipWriter) Close() {
	if g.gz != nil {
		_ = g.gz.Close()
	}
}

func (g *lazyGzipWriter) Flush() {
	if g.gz != nil {
		_ = g.gz.Flush()
	}
	if fl, ok := g.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

func (g *lazyGzipWriter) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
}

// withGzip 对静态文本与普通 JSON 接口开启 Gzip 压缩（自动跳过 SSE 流式接口与二进制下载）
func withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		p := r.URL.Path
		if p == "/api/qrcode" ||
			p == "/api/bazi/interpret" ||
			p == "/api/bazi/naming" ||
			p == "/api/hepan/analyze" ||
			p == "/api/constellation/analyze" ||
			p == "/api/tarot/draw" ||
			p == "/api/divination/cast" ||
			p == "/api/lot/draw" ||
			p == "/api/fun/answer-book/interpret" ||
			p == "/api/fun/dream" ||
			p == "/api/fun/deep-interpret" ||
			p == "/api/chat" ||
			p == "/api/admin/export" {
			next.ServeHTTP(w, r)
			return
		}

		lw := &lazyGzipWriter{ResponseWriter: w}
		defer lw.Close()
		next.ServeHTTP(lw, r)
	})
}
