package server

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"fortune-master/internal/store"
)

// statusRecorder 包装 ResponseWriter 采集状态码，同时保留 http.Flusher 以兼容 SSE 流式推送
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Flush() {
	if fl, ok := sr.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}

// accessLogger 有界异步访问日志器：主流程绝对零阻塞，后台单协程微攒批写入，支持优雅停机刷盘
type accessLogger struct {
	st         *store.Store
	resolveGeo func(ip string) string
	ch         chan store.AccessLog
	stopCh     chan struct{}
	doneCh     chan struct{}
}

func newAccessLogger(st *store.Store, resolveGeo func(ip string) string) *accessLogger {
	al := &accessLogger{
		st:         st,
		resolveGeo: resolveGeo,
		ch:         make(chan store.AccessLog, 1024),
		stopCh:     make(chan struct{}),
		doneCh:     make(chan struct{}),
	}
	if st != nil {
		go al.worker()
	} else {
		close(al.doneCh)
	}
	return al
}

// Shutdown 优雅停机：把通道内剩余日志全部落盘后再退出
func (al *accessLogger) Shutdown() {
	if al == nil {
		return
	}
	select {
	case <-al.stopCh:
		return
	default:
		close(al.stopCh)
	}
	select {
	case <-al.doneCh:
	case <-time.After(5 * time.Second):
	}
}

// Enqueue 非阻塞投递；队列满时静默丢弃，绝不拖慢主流程
func (al *accessLogger) Enqueue(item store.AccessLog) {
	if al == nil || al.st == nil {
		return
	}
	select {
	case al.ch <- item:
	default:
	}
}

func (al *accessLogger) worker() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	const batchSize = 20
	buf := make([]store.AccessLog, 0, batchSize)
	lastCleanDay := ""

	flush := func() {
		if len(buf) == 0 {
			return
		}
		// 在后台异步协程内补全空归属地（自带内存缓存，绝不卡主流程）
		if al.resolveGeo != nil {
			for i := range buf {
				if buf[i].IPLocation == "" || len(buf[i].IPLocation) <= 2 {
					if loc := al.resolveGeo(buf[i].IP); loc != "" {
						buf[i].IPLocation = loc
					}
				}
			}
		}
		_ = al.st.BatchInsertAccessLogs(buf)
		buf = buf[:0]

		// 每天惰性清理一次 30 天前的旧访问日志，防止云端免费库膨胀
		today := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02")
		if today != lastCleanDay {
			lastCleanDay = today
			_ = al.st.CleanupOldAccessLogs(30)
		}
	}

	defer close(al.doneCh)
	for {
		select {
		case item := <-al.ch:
			buf = append(buf, item)
			if len(buf) >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-al.stopCh:
			for {
				select {
				case item := <-al.ch:
					buf = append(buf, item)
				default:
					flush()
					return
				}
			}
		}
	}
}

// shouldSkipAccessLog 跳过静态资源、二维码图片、OPTIONS 预检及后台自身轮询接口
func shouldSkipAccessLog(r *http.Request) bool {
	if r.Method == http.MethodOptions {
		return true
	}
	p := r.URL.Path
	if strings.HasPrefix(p, "/api/admin/") || p == "/api/qrcode" || p == "/api/track" || p == "/favicon.ico" || p == "/favicon.svg" {
		return true
	}
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".css", ".js", ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".woff", ".woff2", ".map":
		return true
	}
	return false
}

// detectProbeOrBot 识别 10 分钟定时保活程序、健康检查、HEAD 探针与常见爬虫脚本
func detectProbeOrBot(r *http.Request) (int, string) {
	p := r.URL.Path
	ua := strings.ToLower(strings.TrimSpace(r.UserAgent()))

	if p == "/api/health" {
		return 1, "健康检查"
	}
	if r.Method == http.MethodHead {
		return 1, "HEAD探针"
	}
	if ua == "" {
		return 1, "空UA探针"
	}

	monitorKeywords := []string{
		"uptimerobot", "cron-job", "cronjob", "render/", "kube-probe",
		"pingdom", "betterstack", "statuscake", "hetrixtools", "freshping",
		"monitor", "healthcheck", "checkly", "github-actions",
	}
	for _, kw := range monitorKeywords {
		if strings.Contains(ua, kw) {
			return 1, "定时探针"
		}
	}

	scriptKeywords := []string{
		"curl/", "wget/", "python-", "aiohttp", "go-http-client",
		"okhttp", "axios/", "node-fetch", "postman", "apifox",
		"bot", "spider", "crawler", "scrapy", "headlesschrome",
	}
	for _, kw := range scriptKeywords {
		if strings.Contains(ua, kw) {
			return 1, "脚本/爬虫"
		}
	}
	return 0, ""
}

func (s *Server) withAccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.accessLog == nil || shouldSkipAccessLog(r) {
			next.ServeHTTP(w, r)
			return
		}

		startedAt := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		ip := clientIP(r)
		loc := s.cachedIPLocation(ip, r)
		ua := r.UserAgent()
		isBot, botLabel := detectProbeOrBot(r)

		rawSrc := strings.TrimSpace(r.Header.Get("X-Source"))
		if rawSrc == "" {
			rawSrc = strings.TrimSpace(r.URL.Query().Get("from"))
		}
		if decoded, err := url.QueryUnescape(rawSrc); err == nil {
			rawSrc = strings.TrimSpace(decoded)
		}

		q := r.URL.RawQuery
		if len(q) > 256 {
			q = q[:256]
		}

		elapsed := time.Since(startedAt)
		durMs := elapsed.Milliseconds()
		if durMs == 0 && elapsed > 0 {
			durMs = 1
		}

		s.accessLog.Enqueue(store.AccessLog{
			CreatedAt:  time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05"),
			Method:     r.Method,
			Path:       r.URL.Path,
			Query:      q,
			StatusCode: rec.status,
			DurationMs: durMs,
			IP:         ip,
			IPLocation: loc,
			Browser:    store.ParseBrowser(ua),
			UserAgent:  ua,
			Referer:    r.Referer(),
			VisitorID:  strings.TrimSpace(r.Header.Get("X-Visitor-Id")),
			Source:     rawSrc,
			IsBot:      isBot,
			BotLabel:   botLabel,
		})
	})
}

func (s *Server) cachedIPLocation(ip string, r *http.Request) string {
	if parsed := net.ParseIP(ip); parsed != nil && (parsed.IsLoopback() || parsed.IsPrivate()) {
		return "本地 / 局域网"
	}
	s.geoMu.RLock()
	loc, ok := s.geoCache[ip]
	s.geoMu.RUnlock()
	if ok && loc != "" {
		return loc
	}
	if cf := strings.TrimSpace(r.Header.Get("CF-IPCountry")); cf != "" {
		return cf
	}
	return ""
}

func (s *Server) handleAdminAccessLogs(w http.ResponseWriter, r *http.Request) {
	if !s.checkAdminAuth(r) {
		writeError(w, http.StatusUnauthorized, "管理员口令无效")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	botMode := r.URL.Query().Get("bot_mode")
	keyword := r.URL.Query().Get("keyword")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	logs, total, err := s.store.QueryAccessLogs(store.AccessLogFilter{
		BotMode: botMode,
		Keyword: keyword,
		Limit:   pageSize,
		Offset:  offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	stats, _ := s.store.GetAccessLogStats()
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":     stats,
		"logs":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (s *Server) handleAdminAccessLogsBatchDelete(w http.ResponseWriter, r *http.Request) {
	if !s.checkAdminAuth(r) {
		writeError(w, http.StatusUnauthorized, "管理员口令无效")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "请选择需要删除的日志")
		return
	}
	if len(req.IDs) > 500 {
		writeError(w, http.StatusBadRequest, "单次最多批量删除 500 条")
		return
	}
	deleted, err := s.store.DeleteAccessLogs(req.IDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": deleted})
}
