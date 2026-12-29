package server

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"fortune-master/internal/bazi"
	"fortune-master/internal/config"
	"fortune-master/internal/llm"
	"fortune-master/internal/store"

	qrcode "github.com/skip2/go-qrcode"
)
type loginAttempt struct {
	fails       int
	lockedUntil time.Time
}

// Server HTTP 服务处理器
type Server struct {
	cfg          *config.Config
	llmClient    *llm.Client
	fallbackLLM  *llm.Client
	store        *store.Store
	staticFS     fs.FS
	limiter      *RateLimiter
	accessLog    *accessLogger
	aiCache      *aiResultCache
	assetVersion string

	authMu   sync.RWMutex
	sessions map[string]time.Time // token -> expireAt
	attempts map[string]*loginAttempt

	geoMu    sync.RWMutex
	geoCache map[string]string
}

func New(cfg *config.Config, st *store.Store, staticFS fs.FS) *Server {
	var fb *llm.Client
	if cfg.LLMFallbackAPIKey != "" {
		fb = llm.NewClient(cfg.LLMFallbackBaseURL, cfg.LLMFallbackAPIKey, cfg.LLMFallbackModel, cfg.LLMProxy)
	}
	srv := &Server{
		cfg:          cfg,
		llmClient:    llm.NewClient(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMProxy),
		fallbackLLM:  fb,
		store:        st,
		staticFS:     staticFS,
		limiter:      NewRateLimiter(cfg.RateLimitPerMin, cfg.RateLimitPerDay),
		aiCache:      newAIResultCache(120, 30*time.Minute),
		assetVersion: strconv.FormatInt(time.Now().Unix(), 36),
		sessions:     make(map[string]time.Time),
		attempts:     make(map[string]*loginAttempt),
		geoCache:     make(map[string]string),
	}
	srv.accessLog = newAccessLogger(st, srv.lookupIPLocation)
	return srv
}

// Shutdown 优雅释放后台异步任务，确保退出前刷盘剩余访问日志
func (s *Server) Shutdown() {
	if s.accessLog != nil {
		s.accessLog.Shutdown()
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/bazi/chart", s.handleBaziChart)
	mux.HandleFunc("/api/bazi/interpret", s.handleBaziInterpret)
	mux.HandleFunc("/api/bazi/daily", s.handleBaziDaily)
	mux.HandleFunc("/api/bazi/naming", s.handleBaziNaming)
	mux.HandleFunc("/api/hepan/analyze", s.handleHepanAnalyze)
	mux.HandleFunc("/api/constellation/analyze", s.handleConstellationAnalyze)
	mux.HandleFunc("/api/tarot/draw", s.handleTarotDraw)
	mux.HandleFunc("/api/divination/cast", s.handleDivinationCast)
	mux.HandleFunc("/api/lot/draw", s.handleLotDraw)
	mux.HandleFunc("/api/fun/answer-book", s.handleAnswerBook)
	mux.HandleFunc("/api/fun/answer-book/interpret", s.handleAnswerBookInterpret)
	mux.HandleFunc("/api/fun/blindbox", s.handleBlindBox)
	mux.HandleFunc("/api/fun/dream", s.handleDreamAnalyze)
	mux.HandleFunc("/api/fun/number", s.handleNumberAnalyze)
	mux.HandleFunc("/api/fun/number-compare", s.handleNumberCompare)
	mux.HandleFunc("/api/fun/name-score", s.handleNameScore)
	mux.HandleFunc("/api/fun/name-match", s.handleNameMatch)
	mux.HandleFunc("/api/fun/star-xiu", s.handleStarXiu)
	mux.HandleFunc("/api/fun/xiu-relation", s.handleXiuRelation)
	mux.HandleFunc("/api/fun/deep-interpret", s.handleExtraFunDeepInterpret)
	mux.HandleFunc("/api/qrcode", s.handleQRCode)
	mux.HandleFunc("/api/chat", s.handleChat)
	mux.HandleFunc("/api/track", s.handleTrack)
	mux.HandleFunc("/api/feedback", s.handleFeedback)
	mux.HandleFunc("/api/record/reply", s.handleRecordReply)

	// 后台管理页与 API
	mux.HandleFunc("/admin", s.handleAdminPage)
	mux.HandleFunc("/api/admin/login", s.handleAdminLogin)
	mux.HandleFunc("/api/admin/logout", s.handleAdminLogout)
	mux.HandleFunc("/api/admin/records", s.handleAdminRecords)
	mux.HandleFunc("/api/admin/records/batch-delete", s.handleAdminBatchDelete)
	mux.HandleFunc("/api/admin/records/", s.handleAdminRecordDelete)
	mux.HandleFunc("/api/admin/export", s.handleAdminExport)
	mux.HandleFunc("/api/admin/access-logs", s.handleAdminAccessLogs)
	mux.HandleFunc("/api/admin/access-logs/batch-delete", s.handleAdminAccessLogsBatchDelete)
	mux.HandleFunc("/favicon.ico", s.handleFavicon)

	fileServer := http.FileServer(http.FS(s.staticFS))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			s.handleIndexPage(w, r)
			return
		}
		if r.URL.Query().Get("v") != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		fileServer.ServeHTTP(w, r)
	})
	return withRecovery(withSecurityAndLimit(withCORS(withGzip(s.withAccessLog(mux)))))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Visitor-Id, X-Source, X-Screen, X-Timezone")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

type userProfileMeta struct {
	UserName   string `json:"user_name"`
	UserGender string `json:"user_gender"`
	UserAge    string `json:"user_age"`
	BirthSolar string `json:"birth_solar"`
	BirthLunar string `json:"birth_lunar"`
	Zodiac     string `json:"zodiac"`
}

func calcAgeStr(solarDate string) string {
	var y, m, d int
	if _, err := fmt.Sscanf(solarDate, "%d年%d月%d日", &y, &m, &d); err != nil || y < 1900 {
		return ""
	}
	now := time.Now().In(time.FixedZone("CST", 8*3600))
	age := now.Year() - y
	if int(now.Month()) < m || (int(now.Month()) == m && now.Day() < d) {
		age--
	}
	if age < 0 {
		age = 0
	}
	return fmt.Sprintf("%d岁", age)
}

func profileFromChart(c *bazi.ChartResult) userProfileMeta {
	if c == nil {
		return userProfileMeta{}
	}
	return userProfileMeta{
		UserName:   c.Name,
		UserGender: c.Gender,
		UserAge:    calcAgeStr(c.SolarDate),
		BirthSolar: c.SolarDate,
		BirthLunar: c.LunarDate,
		Zodiac:     c.Zodiac,
	}
}

func (s *Server) resolveIPLocationAsync(recID int64, ip string) {
	if s.store == nil || recID <= 0 || ip == "" {
		return
	}
	go func() {
		if loc := s.lookupIPLocation(ip); loc != "" {
			_ = s.store.UpdateIPLocation(recID, loc)
		}
	}()
}

func (s *Server) logUserInput(r *http.Request, recType, typeLabel string, profile userProfileMeta, summary string, inputObj any, resultSummary string) int64 {
	if s.store == nil {
		return 0
	}
	rawJSON, _ := json.Marshal(inputObj)
	ua := r.UserAgent()
	ip := clientIP(r)
	initLoc := ""
	if parsed := net.ParseIP(ip); parsed != nil && (parsed.IsLoopback() || parsed.IsPrivate()) {
		initLoc = "本地 / 局域网"
	} else if cfCountry := strings.TrimSpace(r.Header.Get("CF-IPCountry")); cfCountry != "" {
		initLoc = cfCountry
	}

	rawSrc := strings.TrimSpace(r.Header.Get("X-Source"))
	if decoded, err := url.QueryUnescape(rawSrc); err == nil {
		rawSrc = strings.TrimSpace(decoded)
	}
	screenInfo := strings.TrimSpace(r.Header.Get("X-Screen"))
	screenInfo = strings.Replace(screenInfo, "Mobile ", "手机 · ", 1)
	screenInfo = strings.Replace(screenInfo, "Desktop ", "电脑 · ", 1)

	id, _ := s.store.InsertRecord(store.Record{
		RecordType:    recType,
		TypeLabel:     typeLabel,
		UserName:      profile.UserName,
		UserGender:    profile.UserGender,
		UserAge:       profile.UserAge,
		BirthSolar:    profile.BirthSolar,
		BirthLunar:    profile.BirthLunar,
		Zodiac:        profile.Zodiac,
		Summary:       summary,
		InputJSON:     string(rawJSON),
		ResultSummary: resultSummary,
		AIModel:       s.llmClient.Model(),
		IP:            ip,
		IPLocation:    initLoc,
		Source:        rawSrc,
		VisitorID:     strings.TrimSpace(r.Header.Get("X-Visitor-Id")),
		ScreenInfo:    screenInfo,
		ClientTZ:      strings.TrimSpace(r.Header.Get("X-Timezone")),
		Browser:       store.ParseBrowser(ua),
		UserAgent:     ua,
		Referer:       r.Referer(),
		AcceptLang:    r.Header.Get("Accept-Language"),
	})
	if initLoc == "" || len(initLoc) <= 2 {
		s.resolveIPLocationAsync(id, ip)
	}
	return id
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"port":      s.cfg.Port,
		"llm_ready": s.llmClient.IsConfigured(),
		"llm_model": s.llmClient.Model(),
	})
}


func (s *Server) handleQRCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	text := strings.TrimSpace(r.URL.Query().Get("text"))
	if text == "" {
		writeError(w, http.StatusBadRequest, "缺少 text 参数")
		return
	}
	if len([]rune(text)) > 256 {
		writeError(w, http.StatusBadRequest, "二维码内容过长")
		return
	}
	qr, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "二维码生成失败")
		return
	}
	// 使用暗黑玄墨底 + 亮鎏金前景，与观星阁主题浑然一体且保持极高扫码对比度
	qr.BackgroundColor = color.RGBA{0x0D, 0x0F, 0x16, 0xFF}
	qr.ForegroundColor = color.RGBA{0xF5, 0xE1, 0xA4, 0xFF}
	pngBytes, err := qr.PNG(220)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "二维码生成失败")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(pngBytes)
}


func (s *Server) handleTrack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		Event   string          `json:"event"`   // pageview | export | copy
		Detail  string          `json:"detail"`  // 如导出文件名/模块名
		Profile userProfileMeta `json:"profile"` // 可选关联用户档案
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "参数错误")
		return
	}
	labelMap := map[string]string{
		"pageview": "页面访问",
		"export":   "导出长图",
		"copy":     "复制文本",
	}
	label, ok := labelMap[req.Event]
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	summary := strings.TrimSpace(req.Detail)
	if summary == "" {
		summary = label
	}
	s.logUserInput(r, req.Event, label, req.Profile, summary, req, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleFeedback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		RecID int64  `json:"rec_id"`
		Score int    `json:"score"` // 1=超准 2=还可以 3=建议
		Note  string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "参数格式错误")
		return
	}
	if req.RecID <= 0 || req.Score < 1 || req.Score > 3 {
		writeError(w, http.StatusBadRequest, "无效的评价参数")
		return
	}
	if err := s.store.UpdateFeedback(req.RecID, req.Score, req.Note); err != nil {
		writeError(w, http.StatusInternalServerError, "提交评价失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- 后台管理页面与 API ---

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.staticFS, "favicon.svg")
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (s *Server) handleRecordReply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("id")), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "无效的记录 ID")
		return
	}
	reply, status, err := s.store.GetRecordReply(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "未找到该测算记录")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"reply":  reply,
		"status": status,
	})
}

func (s *Server) injectAssetVersion(html string) string {
	v := s.assetVersion
	html = strings.ReplaceAll(html, `href="/css/style.css"`, `href="/css/style.css?v=`+v+`"`)
	html = strings.ReplaceAll(html, `src="/js/share-card.js"`, `src="/js/share-card.js?v=`+v+`"`)
	html = strings.ReplaceAll(html, `src="/js/ui-widgets.js"`, `src="/js/ui-widgets.js?v=`+v+`"`)
	html = strings.ReplaceAll(html, `src="/js/app.js"`, `src="/js/app.js?v=`+v+`"`)
	html = strings.ReplaceAll(html, `</head>`, `<script>window.__ASSET_VER__="`+v+`";</script></head>`)
	return html
}

func (s *Server) handleIndexPage(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.staticFS, "index.html")
	if err != nil {
		http.Error(w, "index page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	_, _ = w.Write([]byte(s.injectAssetVersion(string(data))))
}

func (s *Server) handleAdminPage(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(s.staticFS, "admin.html")
	if err != nil {
		http.Error(w, "admin page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	_, _ = w.Write([]byte(s.injectAssetVersion(string(data))))
}

