package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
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

	qrcode "github.com/skip2/go-qrcode"

	"fortune-master/internal/bazi"
	"fortune-master/internal/config"
	"fortune-master/internal/llm"
	"fortune-master/internal/prompt"
	"fortune-master/internal/store"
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
			w.Header().Set("Cache-Control", "public, max-age=604800")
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

func (s *Server) handleBaziChart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "请填写姓名（姓名与生辰同参，推演更精准）")
		return
	}
	chart, err := bazi.Calculate(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"chart":   chart,
		"context": prompt.FormatChartContext(chart),
	})
}

func (s *Server) handleBaziInterpret(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "请填写姓名（姓名与生辰同参，推演更精准）")
		return
	}
	chart, err := bazi.Calculate(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	focus := req.Focus
	if focus == "" {
		focus = "综合"
	}
	summary := fmt.Sprintf("关注:%s", focus)
	resSummary := fmt.Sprintf("%s %s %s %s｜%s｜喜用:%s",
		chart.Pillars[0].GanZhi, chart.Pillars[1].GanZhi, chart.Pillars[2].GanZhi, chart.Pillars[3].GanZhi,
		chart.Strength, strings.Join(chart.Favorable, "、"))
	recID := s.logUserInput(r, "bazi", "八字精批", profileFromChart(chart), summary, req, resSummary)

	s.streamSSE(w, r, recID, "chart", map[string]any{
		"chart":   chart,
		"daily":   bazi.CalcDailyFortune(chart, time.Now()),
		"context": prompt.FormatChartContext(chart),
	}, prompt.BuildPersonalMessages(chart, req.Focus))
}

func (s *Server) handleBaziDaily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	chart, err := bazi.Calculate(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	daily := bazi.CalcDailyFortune(chart, time.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"chart": chart,
		"daily": daily,
	})
}

type namingReq struct {
	Chart      bazi.ChartRequest `json:"chart"`
	Mode       string            `json:"mode"`
	Surname    string            `json:"surname"`
	Style      string            `json:"style"`
	CharCount  string            `json:"char_count"`
	AvoidChars string            `json:"avoid_chars"`
}

func (s *Server) handleBaziNaming(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req namingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	chart, err := bazi.Calculate(req.Chart)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	summary := fmt.Sprintf("模式:%s · 姓氏:%s · 风格:%s", req.Mode, req.Surname, req.Style)
	if strings.TrimSpace(req.AvoidChars) != "" {
		summary += " · 禁用:" + strings.TrimSpace(req.AvoidChars)
	}
	recID := s.logUserInput(r, "naming", "五行赐名", profileFromChart(chart), summary, req, "喜用:"+strings.Join(chart.Favorable, "、"))
	msgs := prompt.BuildNamingMessages(chart, req.Mode, req.Surname, req.Style, req.CharCount, req.AvoidChars)
	s.streamSSE(w, r, recID, "chart", map[string]any{
		"chart": chart,
	}, msgs)
}

func (s *Server) handleHepanAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.HepanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	nameA := strings.TrimSpace(req.PersonA.Name)
	nameB := strings.TrimSpace(req.PersonB.Name)
	if nameA == "" || nameB == "" {
		writeError(w, http.StatusBadRequest, "请填写双方的姓名后再开启缘分合盘")
		return
	}
	if nameA == nameB && req.PersonA.Gender == req.PersonB.Gender &&
		req.PersonA.CalendarType == req.PersonB.CalendarType &&
		req.PersonA.Year == req.PersonB.Year && req.PersonA.Month == req.PersonB.Month &&
		req.PersonA.Day == req.PersonB.Day && req.PersonA.Hour == req.PersonB.Hour &&
		req.PersonA.UnknownHour == req.PersonB.UnknownHour {
		writeError(w, http.StatusBadRequest, "双方姓名与生辰完全一致，请核对第二位信息")
		return
	}
	hp, err := bazi.AnalyzeHepan(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	profA := profileFromChart(hp.PersonA)
	profB := profileFromChart(hp.PersonB)
	hepanProfile := userProfileMeta{
		UserName:   hp.PersonA.Name + " × " + hp.PersonB.Name,
		UserGender: hp.PersonA.Gender + " × " + hp.PersonB.Gender,
		UserAge:    profA.UserAge + " × " + profB.UserAge,
		BirthSolar: hp.PersonA.SolarDate + " | " + hp.PersonB.SolarDate,
		BirthLunar: hp.PersonA.LunarDate + " | " + hp.PersonB.LunarDate,
		Zodiac:     hp.PersonA.Zodiac + " × " + hp.PersonB.Zodiac,
	}
	summary := fmt.Sprintf("关系:%s", hp.Relation)
	resSummary := fmt.Sprintf("契合度 %d/100｜%s", hp.Score, hp.MatchType)
	recID := s.logUserInput(r, "hepan", "缘分合盘", hepanProfile, summary, req, resSummary)

	s.streamSSE(w, r, recID, "hepan", map[string]any{
		"hepan":   hp,
		"context": prompt.FormatHepanContext(hp),
	}, prompt.BuildHepanMessages(hp))
}

func (s *Server) handleConstellationAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.ConstellationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if req.Mode == "match" {
		if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.NameB) == "" {
			writeError(w, http.StatusBadRequest, "请填写双方的姓名后再测算星座配对")
			return
		}
	}
	res, err := bazi.AnalyzeConstellation(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var profile userProfileMeta
	var summary, resSummary string
	if res.Mode == "match" && res.SignB != nil {
		ageA := calcAgeStr(res.BirthSolar)
		ageB := calcAgeStr(res.BirthSolarB)
		agePair := ""
		if ageA != "" || ageB != "" {
			agePair = strings.TrimSpace(ageA + " × " + ageB)
		}
		birthSolarPair := strings.Trim(res.BirthSolar+" | "+res.BirthSolarB, " |")
		if birthSolarPair == "" {
			birthSolarPair = res.Sign.Name + " × " + res.SignB.Name
		}
		birthLunarPair := strings.Trim(res.BirthLunar+" | "+res.BirthLunarB, " |")
		zodiacPair := strings.Trim(res.Zodiac+" × "+res.ZodiacB, " ×")
		profile = userProfileMeta{
			UserName:   res.Name + " × " + res.NameB,
			UserGender: res.Gender + " × " + res.GenderB,
			UserAge:    agePair,
			BirthSolar: birthSolarPair,
			BirthLunar: birthLunarPair,
			Zodiac:     zodiacPair,
		}
		summary = fmt.Sprintf("星座配对 · %s · %s(%s) × %s(%s)", res.Relation, res.Name, res.Sign.Name, res.NameB, res.SignB.Name)
		resSummary = fmt.Sprintf("契合度 %d/100｜%s", res.MatchScore, res.MatchType)
	} else {
		if res.BaziChart != nil {
			profile = profileFromChart(res.BaziChart)
		} else {
			solarText := res.BirthSolar
			if solarText == "" {
				solarText = res.Sign.Name + " (" + res.Sign.DateRange + ")"
			}
			profile = userProfileMeta{
				UserName:   res.Name,
				UserGender: res.Gender,
				UserAge:    calcAgeStr(res.BirthSolar),
				BirthSolar: solarText,
				BirthLunar: res.BirthLunar,
				Zodiac:     res.Zodiac,
			}
		}
		summary = fmt.Sprintf("%s%s · 关注:%s", res.Sign.Name, res.Sign.Symbol, res.Focus)
		resSummary = fmt.Sprintf("%s · %s · 今日能量 %d/100", res.Sign.Element, res.Sign.Modality, res.TodayScore)
	}

	recID := s.logUserInput(r, "constellation", "十二星座", profile, summary, req, resSummary)
	s.streamSSE(w, r, recID, "constellation", map[string]any{
		"constellation": res,
		"context":       prompt.FormatConstellationContext(res),
	}, prompt.BuildConstellationMessages(res))
}

func (s *Server) handleDivinationCast(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.DivinationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if len([]rune(strings.TrimSpace(req.Question))) < 2 {
		writeError(w, http.StatusBadRequest, "请先输入心中所问之事（至少 2 个字）")
		return
	}
	if req.Mode == "number" && (req.Num1 <= 0 || req.Num2 <= 0) {
		writeError(w, http.StatusBadRequest, "报数起卦请至少输入前两个正整数")
		return
	}
	res := bazi.CastMeihua(req)
	ctxText := fmt.Sprintf("【周易梅花易数】所问：%s｜本卦：%s｜互卦：%s｜变卦：%s｜%s｜%s",
		res.Question, res.MainHex.Name, res.MutualHex.Name, res.ChangedHex.Name, res.MovingLineStr, res.TiYongRel)
	summary := fmt.Sprintf("[%s] %s", res.Category, res.Question)
	resSummary := fmt.Sprintf("%s之%s｜%s｜%s", res.MainHex.Name, res.ChangedHex.Name, res.MovingLineStr, res.Tendency)
	recID := s.logUserInput(r, "divination", "周易起卦", userProfileMeta{}, summary, req, resSummary)

	s.streamSSE(w, r, recID, "divination", map[string]any{
		"divination": res,
		"context":    ctxText,
	}, prompt.BuildDivinationMessages(res))
}

func (s *Server) handleLotDraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.LotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	lot := bazi.DrawFortuneLot()
	ctxText := fmt.Sprintf("【观星灵签】%s（%s）｜典故：%s｜签诗：%s｜所问：%s",
		lot.Title, lot.Level, lot.Allusion, strings.ReplaceAll(lot.Poem, "\n", " "), req.Question)
	qText := strings.TrimSpace(req.Question)
	if qText == "" {
		qText = "综合祈福"
	}
	summary := fmt.Sprintf("[%s] %s", req.Category, qText)
	resSummary := fmt.Sprintf("%s（%s）", lot.Title, lot.Level)
	recID := s.logUserInput(r, "lot", "观星灵签", userProfileMeta{}, summary, req, resSummary)

	s.streamSSE(w, r, recID, "lot", map[string]any{
		"lot":      lot,
		"question": req.Question,
		"category": req.Category,
		"context":  ctxText,
	}, prompt.BuildLotMessages(lot, req.Question, req.Category))
}

func (s *Server) handleTarotDraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.TarotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if len([]rune(strings.TrimSpace(req.Question))) < 2 {
		writeError(w, http.StatusBadRequest, "请先输入你想占卜的具体问题（至少 2 个字）")
		return
	}
	tarot := bazi.DrawTarotSpread(req)
	ctxText := prompt.FormatTarotContext(tarot)

	cardNames := make([]string, 0, len(tarot.Cards))
	for _, c := range tarot.Cards {
		cardNames = append(cardNames, fmt.Sprintf("%s(%s)", c.Name, c.OrientText))
	}
	summary := fmt.Sprintf("[%s] %s", tarot.Category, tarot.Question)
	resSummary := strings.Join(cardNames, " / ")
	profile := userProfileMeta{UserName: strings.TrimSpace(req.Name)}
	recID := s.logUserInput(r, "tarot", "韦特塔罗", profile, summary, req, resSummary)

	s.streamSSE(w, r, recID, "tarot", map[string]any{
		"tarot":   tarot,
		"context": ctxText,
	}, prompt.BuildTarotMessages(tarot))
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

func (s *Server) handleAnswerBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		Question string `json:"question"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ans := bazi.DrawAnswerBook(req.Question)
	ctxText := prompt.FormatAnswerBookContext(ans)
	s.logUserInput(r, "answer_book", "答案之书", userProfileMeta{}, ans.Question, req, fmt.Sprintf("第%d页：%s", ans.No, ans.Answer))
	writeJSON(w, http.StatusOK, map[string]any{
		"answer":  ans,
		"context": ctxText,
	})
}

func (s *Server) handleAnswerBookInterpret(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.AnswerBookItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Answer) == "" {
		writeError(w, http.StatusBadRequest, "请先翻开答案之书再请大师深解")
		return
	}
	ctxText := prompt.FormatAnswerBookContext(&req)
	recID := s.logUserInput(r, "answer_book_ai", "答案深解", userProfileMeta{}, req.Question, req, req.Answer)
	s.streamSSE(w, r, recID, "answer_book", map[string]any{
		"answer":  req,
		"context": ctxText,
	}, prompt.BuildAnswerBookMessages(&req))
}

func (s *Server) handleBlindBox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	box := bazi.OpenDailyBlindBox()
	s.logUserInput(r, "blindbox", "今日盲盒", userProfileMeta{}, "拆开今日好运盲盒", map[string]any{"date": box.Date}, fmt.Sprintf("%s（%d分）", box.Keyword, box.LuckyScore))
	writeJSON(w, http.StatusOK, map[string]any{
		"blindbox": box,
	})
}

func (s *Server) handleDreamAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req prompt.DreamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if len([]rune(req.Content)) < 4 {
		writeError(w, http.StatusBadRequest, "请简单描述一下你昨晚梦到的片段（至少 4 个字）")
		return
	}
	if strings.TrimSpace(req.Mood) == "" {
		req.Mood = "奇幻难忘"
	}
	drawnAt := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04")
	ctxText := prompt.FormatDreamContext(req, drawnAt)
	summary := fmt.Sprintf("[%s] %s", req.Mood, req.Content)
	profile := userProfileMeta{UserName: strings.TrimSpace(req.Name)}
	recID := s.logUserInput(r, "dream", "周公解梦", profile, summary, req, "梦境破译")

	s.streamSSE(w, r, recID, "dream", map[string]any{
		"dream": map[string]any{
			"name":     strings.TrimSpace(req.Name),
			"mood":     req.Mood,
			"content":  req.Content,
			"drawn_at": drawnAt,
		},
		"context": ctxText,
	}, prompt.BuildDreamMessages(req, drawnAt))
}

func (s *Server) handleNumberAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NumberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeNumber(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	summary := fmt.Sprintf("[%s] %s", res.CatLabel, res.Value)
	resSummary := fmt.Sprintf("%d分（%s）· 第%d数「%s」", res.Score, res.Level, res.ShuliNum, res.ShuliTitle)
	s.logUserInput(r, "number", "号码吉凶", userProfileMeta{}, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleNameScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NameScoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeNameScore(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{UserName: res.Name, UserGender: res.Gender}
	summary := fmt.Sprintf("姓名测分 · %s（%s）", res.Name, res.Gender)
	resSummary := fmt.Sprintf("%d分（%s）· 三才 %s", res.Score, res.Level, res.Sancai)
	s.logUserInput(r, "name_score", "姓名测分", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleNameMatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NameMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeNameMatch(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{UserName: res.NameA + " × " + res.NameB}
	summary := fmt.Sprintf("姓名速配 · %s · %s × %s", res.Relation, res.NameA, res.NameB)
	resSummary := fmt.Sprintf("%d分 · %s", res.Score, res.MatchType)
	s.logUserInput(r, "name_match", "姓名速配", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleStarXiu(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.StarXiuRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeStarXiu(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{
		UserName:   res.Name,
		UserAge:    calcAgeStr(res.SolarDate),
		BirthSolar: res.SolarDate,
	}
	summary := fmt.Sprintf("本命星宿 · %s（%s）", res.Name, res.SolarDate)
	resSummary := fmt.Sprintf("%s（%s · %s）", res.Xiu.Name, res.Xiu.Palace, res.Xiu.Element)
	s.logUserInput(r, "star_xiu", "本命星宿", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleNumberCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.NumberCompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.CompareNumbers(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	summary := fmt.Sprintf("多号选优 · %s × %d个", res.CatLabel, len(res.Items))
	resSummary := fmt.Sprintf("首选 %s（%d分 · %s）", res.Best.Value, res.Best.Score, res.Best.Level)
	s.logUserInput(r, "number", "号码选优", userProfileMeta{}, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleXiuRelation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req bazi.XiuRelationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	res, err := bazi.AnalyzeXiuRelation(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profile := userProfileMeta{
		UserName:   res.PersonA.Name + " × " + res.PersonB.Name,
		BirthSolar: res.PersonA.SolarDate + " | " + res.PersonB.SolarDate,
	}
	summary := fmt.Sprintf("星宿关系 · %s(%s) × %s(%s)", res.PersonA.Name, res.PersonA.Xiu.Name, res.PersonB.Name, res.PersonB.Xiu.Name)
	resSummary := fmt.Sprintf("%s%s · %d分", res.Distance, res.RelationType, res.Score)
	s.logUserInput(r, "star_xiu", "星宿关系", profile, summary, req, resSummary)
	writeJSON(w, http.StatusOK, map[string]any{"result": res})
}

func (s *Server) handleExtraFunDeepInterpret(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req struct {
		Kind    string          `json:"kind"` // number | number_compare | name_score | name_match | star_xiu | xiu_relation
		Context string          `json:"context"`
		Summary string          `json:"summary"`
		Profile userProfileMeta `json:"profile"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Context) == "" {
		writeError(w, http.StatusBadRequest, "请先完成测算后再请大师深解")
		return
	}
	labelMap := map[string]string{
		"number":         "号码深解",
		"number_compare": "选号深解",
		"name_score":     "姓名深解",
		"name_match":     "速配深解",
		"star_xiu":       "星宿深解",
		"xiu_relation":   "宿曜深解",
	}
	label := labelMap[req.Kind]
	if label == "" {
		label = "趣味深解"
	}
	recID := s.logUserInput(r, "fun_deep", label, req.Profile, strings.TrimSpace(req.Summary), req, label)
	s.streamSSE(w, r, recID, "fun_deep", map[string]any{
		"kind":    req.Kind,
		"context": req.Context,
	}, prompt.BuildExtraFunMessages(req.Kind, req.Context))
}

type chatReq struct {
	Context  string          `json:"context"`
	History  []llm.Message   `json:"history"`
	Question string          `json:"question"`
	Profile  userProfileMeta `json:"profile"`
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var req chatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}
	if strings.TrimSpace(req.Question) == "" {
		writeError(w, http.StatusBadRequest, "请输入你想追问的问题")
		return
	}
	if strings.TrimSpace(req.Context) == "" {
		writeError(w, http.StatusBadRequest, "请先完成测算后再向大师追问")
		return
	}

	if req.Profile.UserAge == "" && req.Profile.BirthSolar != "" {
		req.Profile.UserAge = calcAgeStr(req.Profile.BirthSolar)
	}
	recID := s.logUserInput(r, "chat", "大师追问", req.Profile, strings.TrimSpace(req.Question), map[string]any{
		"question": req.Question,
		"profile":  req.Profile,
		"context":  req.Context,
	}, "追问对话")
	msgs := prompt.BuildFollowupMessages(req.Context, req.History, req.Question)
	s.streamSSE(w, r, recID, "", nil, msgs)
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

func (s *Server) injectAssetVersion(html string) string {
	v := s.assetVersion
	html = strings.ReplaceAll(html, `href="/css/style.css"`, `href="/css/style.css?v=`+v+`"`)
	html = strings.ReplaceAll(html, `src="/js/share-card.js"`, `src="/js/share-card.js?v=`+v+`"`)
	html = strings.ReplaceAll(html, `src="/js/app.js"`, `src="/js/app.js?v=`+v+`"`)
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

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	ip := clientIP(r)
	now := time.Now()

	s.authMu.Lock()
	att, exists := s.attempts[ip]
	if exists && now.Before(att.lockedUntil) {
		remain := int(time.Until(att.lockedUntil).Minutes()) + 1
		s.authMu.Unlock()
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf("输错次数过多，请 %d 分钟后再试", remain))
		return
	}
	s.authMu.Unlock()

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求参数格式错误")
		return
	}

	userOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.Username)), []byte(s.cfg.AdminUsername)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.Password)), []byte(s.cfg.AdminPassword)) == 1

	s.authMu.Lock()
	defer s.authMu.Unlock()

	if !userOK || !passOK {
		if att == nil {
			att = &loginAttempt{}
			s.attempts[ip] = att
		}
		att.fails++
		if att.fails >= 5 {
			att.lockedUntil = now.Add(15 * time.Minute)
			att.fails = 0
			writeError(w, http.StatusTooManyRequests, "连续输错 5 次，该 IP 已锁定 15 分钟")
			return
		}
		writeError(w, http.StatusUnauthorized, fmt.Sprintf("用户名或密码错误（剩余 %d 次尝试机会）", 5-att.fails))
		return
	}

	delete(s.attempts, ip)
	// 惰性清理过期会话与已解锁的失败记录，防止长期运行内存增长
	for tk, exp := range s.sessions {
		if now.After(exp) {
			delete(s.sessions, tk)
		}
	}
	for k, v := range s.attempts {
		if v != nil && !v.lockedUntil.IsZero() && now.After(v.lockedUntil) {
			delete(s.attempts, k)
		}
	}
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	token := hex.EncodeToString(buf)
	s.sessions[token] = now.Add(24 * time.Hour)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"token": token,
	})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	token := extractBearerToken(r)
	if token != "" {
		s.authMu.Lock()
		delete(s.sessions, token)
		s.authMu.Unlock()
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func (s *Server) checkAdminAuth(r *http.Request) bool {
	token := extractBearerToken(r)
	if token == "" {
		return false
	}
	s.authMu.RLock()
	exp, ok := s.sessions[token]
	s.authMu.RUnlock()
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		s.authMu.Lock()
		delete(s.sessions, token)
		s.authMu.Unlock()
		return false
	}
	return true
}

func (s *Server) handleAdminRecords(w http.ResponseWriter, r *http.Request) {
	if !s.checkAdminAuth(r) {
		writeError(w, http.StatusUnauthorized, "管理员口令无效")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	recType := r.URL.Query().Get("type")
	aiStatus := r.URL.Query().Get("ai_status")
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

	records, total, err := s.store.QueryRecords(store.QueryFilter{
		RecordType: recType,
		AIStatus:   aiStatus,
		Keyword:    keyword,
		Limit:      pageSize,
		Offset:     offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	stats, _ := s.store.GetStats()
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":     stats,
		"records":   records,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (s *Server) handleAdminRecordDelete(w http.ResponseWriter, r *http.Request) {
	if !s.checkAdminAuth(r) {
		writeError(w, http.StatusUnauthorized, "管理员口令无效")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 DELETE 请求")
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/admin/records/")
	id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "无效的记录 ID")
		return
	}
	if err := s.store.DeleteRecord(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminBatchDelete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "请选择需要删除的记录")
		return
	}
	if len(req.IDs) > 500 {
		writeError(w, http.StatusBadRequest, "单次最多批量删除 500 条记录")
		return
	}
	deleted, err := s.store.DeleteRecords(req.IDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": deleted})
}

func (s *Server) handleAdminExport(w http.ResponseWriter, r *http.Request) {
	if !s.checkAdminAuth(r) {
		writeError(w, http.StatusUnauthorized, "管理员口令无效")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	recType := r.URL.Query().Get("type")
	aiStatus := r.URL.Query().Get("ai_status")
	keyword := r.URL.Query().Get("keyword")

	records, _, err := s.store.QueryRecords(store.QueryFilter{
		RecordType: recType,
		AIStatus:   aiStatus,
		Keyword:    keyword,
		Limit:      5000,
		Offset:     0,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	nowStr := time.Now().In(time.FixedZone("CST", 8*3600)).Format("20060102_1504")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="tianji_records_%s.csv"`, nowStr))
	// 写入 UTF-8 BOM，确保 Excel 直接双击打开不乱码
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"ID", "时间", "业务类型", "姓名", "性别", "年龄", "公历生日", "农历生日", "生肖",
		"输入摘要", "排盘/抽签摘要", "AI状态", "AI模型", "耗时(ms)", "字数",
		"IP", "归属地", "来源渠道", "匿名访客ID", "屏幕", "时区", "浏览器", "来源页",
		"原始输入JSON", "AI回复全文",
	})
	for _, rec := range records {
		_ = cw.Write([]string{
			strconv.FormatInt(rec.ID, 10),
			rec.CreatedAt,
			safeCSVCell(rec.TypeLabel),
			safeCSVCell(rec.UserName),
			safeCSVCell(rec.UserGender),
			safeCSVCell(rec.UserAge),
			safeCSVCell(rec.BirthSolar),
			safeCSVCell(rec.BirthLunar),
			safeCSVCell(rec.Zodiac),
			safeCSVCell(rec.Summary),
			safeCSVCell(rec.ResultSummary),
			safeCSVCell(rec.AIStatus),
			safeCSVCell(rec.AIModel),
			strconv.FormatInt(rec.AIDurationMs, 10),
			strconv.Itoa(rec.AIChars),
			safeCSVCell(rec.IP),
			safeCSVCell(rec.IPLocation),
			safeCSVCell(rec.Source),
			safeCSVCell(rec.VisitorID),
			safeCSVCell(rec.ScreenInfo),
			safeCSVCell(rec.ClientTZ),
			safeCSVCell(rec.Browser),
			safeCSVCell(rec.Referer),
			safeCSVCell(rec.InputJSON),
			safeCSVCell(rec.AIReply),
		})
	}
	cw.Flush()
}

// safeCSVCell 防止 Excel 打开 CSV 时将用户输入以 =/+/-/@ 开头的内容当公式执行
func safeCSVCell(s string) string {
	if s == "" {
		return ""
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func (s *Server) streamSSE(w http.ResponseWriter, r *http.Request, recID int64, initEvent string, initPayload any, messages []llm.Message) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "当前环境不支持流式推送")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	sendEvent := func(event string, payload any) {
		b, _ := json.Marshal(payload)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(b))
		flusher.Flush()
	}

	if initEvent != "" && initPayload != nil {
		sendEvent(initEvent, initPayload)
	}

	// 对确定性排盘（八字精批/缘分合盘/十二星座）启用 30 分钟短时缓存，避免相同命盘重复扣费
	cacheKey := ""
	if s.aiCache != nil && (initEvent == "chart" || initEvent == "hepan" || initEvent == "constellation") {
		cacheKey = makeCacheKey(initEvent, messages)
		if cachedReply, cachedModel, hit := s.aiCache.Get(cacheKey); hit {
			sendEvent("status", map[string]any{
				"stage":   "writing",
				"message": "命盘已推演就绪，大师正在快速落笔...",
				"model":   cachedModel,
			})
			runes := []rune(cachedReply)
			step := 36
			for i := 0; i < len(runes); i += step {
				end := i + step
				if end > len(runes) {
					end = len(runes)
				}
				sendEvent("delta", map[string]string{"text": string(runes[i:end])})
				time.Sleep(12 * time.Millisecond)
			}
			if recID > 0 {
				_ = s.store.UpdateAIMetrics(recID, cachedReply, cachedModel+" (缓存)", "成功", 280, len(runes))
			}
			sendEvent("done", map[string]any{"ok": true, "rec_id": recID})
			return
		}
	}

	// 公网防刷 IP 限流保护（排盘/抽牌等本地计算照常展示，仅保护大模型额度）
	if allowed, msg := s.limiter.Allow(clientIP(r)); !allowed {
		if recID > 0 {
			_ = s.store.UpdateAIMetrics(recID, "", s.llmClient.Model(), "限流", 0, 0)
		}
		sendEvent("error", map[string]any{
			"code":    "RATE_LIMITED",
			"message": msg,
		})
		sendEvent("done", map[string]any{"ok": false})
		return
	}

	if !s.llmClient.IsConfigured() {
		if recID > 0 {
			_ = s.store.UpdateAIMetrics(recID, "", s.llmClient.Model(), "未配置", 0, 0)
		}
		sendEvent("error", map[string]any{
			"code":    "LLM_NOT_CONFIGURED",
			"message": llm.ErrNotConfigured.Error(),
		})
		sendEvent("done", map[string]any{"ok": false})
		return
	}

	startedAt := time.Now()
	sendEvent("status", map[string]any{
		"stage":   "connecting",
		"message": "正在连接观星大模型，请稍候...",
		"model":   s.llmClient.Model(),
	})

	reasoningNotified := false
	writingNotified := false
	var fullReply strings.Builder
	usedModel, err := s.llmClient.StreamChatWithFallback(r.Context(), s.fallbackLLM, messages, llm.StreamCallbacks{
		OnConnected: func() {
			sendEvent("status", map[string]any{
				"stage":   "thinking",
				"message": "连接成功，大师正在凝神观象推演命盘...",
				"model":   s.llmClient.Model(),
			})
		},
		OnReasoning: func(delta string) error {
			if !reasoningNotified {
				reasoningNotified = true
				sendEvent("status", map[string]any{
					"stage":   "reasoning",
					"message": "大师正在深度推算五行喜忌与流年走势...",
					"model":   s.llmClient.Model(),
				})
			}
			sendEvent("reasoning", map[string]string{"text": delta})
			return nil
		},
		OnDelta: func(delta string) error {
			if !writingNotified {
				writingNotified = true
				sendEvent("status", map[string]any{
					"stage":   "writing",
					"message": "大师正在落笔批注...",
					"model":   s.llmClient.Model(),
				})
			}
			fullReply.WriteString(delta)
			sendEvent("delta", map[string]string{"text": delta})
			return nil
		},
	})
	durationMs := time.Since(startedAt).Milliseconds()
	replyStr := fullReply.String()
	replyChars := len([]rune(replyStr))
	if usedModel == "" {
		usedModel = s.llmClient.Model()
	}
	if err != nil {
		// 将完整底层错误信息写入后台数据库，方便管理员排查，绝不裸露给前台用户
		loggedReply := fmt.Sprintf("[系统错误日志] %s", err.Error())
		if replyStr != "" {
			loggedReply = replyStr + "\n\n" + loggedReply
		}
		if recID > 0 {
			_ = s.store.UpdateAIMetrics(recID, loggedReply, usedModel, "失败", durationMs, replyChars)
		}
		code := "LLM_ERROR"
		userMsg := friendlyAIError(err)
		if errors.Is(err, llm.ErrNotConfigured) {
			code = "LLM_NOT_CONFIGURED"
			userMsg = err.Error()
		}
		sendEvent("error", map[string]any{
			"code":    code,
			"message": userMsg,
		})
		sendEvent("done", map[string]any{"ok": false, "rec_id": recID})
		return
	}

	if cacheKey != "" && replyChars > 50 {
		s.aiCache.Set(cacheKey, replyStr, usedModel)
	}
	if recID > 0 {
		_ = s.store.UpdateAIMetrics(recID, replyStr, usedModel, "成功", durationMs, replyChars)
	}
	sendEvent("done", map[string]any{"ok": true, "rec_id": recID})
}

func friendlyAIError(err error) string {
	if err == nil {
		return "推演服务偶发波动，请稍后重试"
	}
	low := strings.ToLower(err.Error())
	switch {
	case strings.Contains(low, "503") || strings.Contains(low, "service_busy") || strings.Contains(low, "429") || strings.Contains(low, "rate") || strings.Contains(low, "overloaded"):
		return "当前观星问卜人数较多，服务暂时繁忙，请稍候几秒后点击重新推演"
	case strings.Contains(low, "timeout") || strings.Contains(low, "deadline") || strings.Contains(low, "eof"):
		return "推演连接响应超时，请点击下方按钮重新推演"
	case strings.Contains(low, "401") || strings.Contains(low, "403") || strings.Contains(low, "invalid_api_key"):
		return "推演服务暂时维护中，请稍后再试"
	default:
		return "当前网络或推演服务偶发波动，请点击下方按钮重新推演"
	}
}
