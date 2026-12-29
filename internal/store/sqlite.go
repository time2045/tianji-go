package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

var cstLoc = time.FixedZone("CST", 8*3600)

// Record 单条用户测算/追问/行为完整记录
type Record struct {
	ID            int64  `json:"id"`
	CreatedAt     string `json:"created_at"`
	RecordType    string `json:"record_type"`
	TypeLabel     string `json:"type_label"`
	UserName      string `json:"user_name"`
	UserGender    string `json:"user_gender"`
	UserAge       string `json:"user_age"`
	BirthSolar    string `json:"birth_solar"`
	BirthLunar    string `json:"birth_lunar"`
	Zodiac        string `json:"zodiac"`
	Summary       string `json:"summary"`
	InputJSON     string `json:"input_json"`
	ResultSummary string `json:"result_summary"`
	AIReply       string `json:"ai_reply"`
	AIModel       string `json:"ai_model"`
	AIStatus      string `json:"ai_status"`
	AIDurationMs  int64  `json:"ai_duration_ms"`
	AIChars       int    `json:"ai_chars"`
	IP            string `json:"ip"`
	IPLocation    string `json:"ip_location"`
	Source        string `json:"source"`
	VisitorID     string `json:"visitor_id"`
	ScreenInfo    string `json:"screen_info"`
	ClientTZ      string `json:"client_tz"`
	Browser       string `json:"browser"`
	UserAgent     string `json:"user_agent"`
	Referer       string `json:"referer"`
	AcceptLang    string `json:"accept_lang"`
	FeedbackScore int    `json:"feedback_score"` // 0=未评价 1=超准 2=还可以 3=建议
	FeedbackNote  string `json:"feedback_note"`
}

// QueryFilter 后台多维筛选与分页条件
type QueryFilter struct {
	RecordType string
	AIStatus   string
	Keyword    string
	Limit      int
	Offset     int
}

// DailyPoint 单日趋势点
type DailyPoint struct {
	Date     string `json:"date"`     // MM-DD
	Readings int    `json:"readings"` // 当日测算/追问次数
	PV       int    `json:"pv"`       // 当日页面访问量
}

// SourceStat 推广渠道统计
type SourceStat struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
}

// Stats 后台总览运营统计
type Stats struct {
	TotalCount     int            `json:"total_count"`      // 测算/追问总次数（不含 pageview/export）
	TodayCount     int            `json:"today_count"`      // 今日测算/追问次数
	UniqueVisitors int            `json:"unique_visitors"`  // 独立访客数（优先按 visitor_id，兜底 IP）
	TodayPV        int            `json:"today_pv"`         // 今日页面访问量
	TotalExports   int            `json:"total_exports"`    // 累计导出长图/复制次数
	AISuccessRate  int            `json:"ai_success_rate"`  // AI 成功率（0-100）
	AvgAIMs        int64          `json:"avg_ai_ms"`        // AI 平均耗时(ms)
	FeedbackGood   int            `json:"feedback_good"`    // 超准/好评数
	FeedbackTotal  int            `json:"feedback_total"`   // 总评价数
	DailyTrend     []DailyPoint   `json:"daily_trend"`      // 近 7 日趋势
	TopSources     []SourceStat   `json:"top_sources"`      // 渠道排行 Top 5
	ByType         map[string]int `json:"by_type"`
}

// Store 双模存储管理器（配置 DATABASE_URL 使用 PostgreSQL，否则使用本地 SQLite）
type Store struct {
	db         *sql.DB
	isPostgres bool
	label      string
}

// Open 自动根据 databaseURL 选择 PostgreSQL 或本地 SQLite
func Open(databaseURL, sqlitePath string) (*Store, error) {
	dsn := strings.TrimSpace(databaseURL)
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		return openPostgres(dsn)
	}
	return openSQLite(sqlitePath)
}

var extraColumns = []struct {
	name string
	def  string
}{
	{"user_name", "TEXT NOT NULL DEFAULT ''"},
	{"user_gender", "TEXT NOT NULL DEFAULT ''"},
	{"user_age", "TEXT NOT NULL DEFAULT ''"},
	{"birth_solar", "TEXT NOT NULL DEFAULT ''"},
	{"birth_lunar", "TEXT NOT NULL DEFAULT ''"},
	{"zodiac", "TEXT NOT NULL DEFAULT ''"},
	{"ai_model", "TEXT NOT NULL DEFAULT ''"},
	{"ai_status", "TEXT NOT NULL DEFAULT ''"},
	{"ai_duration_ms", "BIGINT NOT NULL DEFAULT 0"},
	{"ai_chars", "INTEGER NOT NULL DEFAULT 0"},
	{"ip_location", "TEXT NOT NULL DEFAULT ''"},
	{"source", "TEXT NOT NULL DEFAULT ''"},
	{"visitor_id", "TEXT NOT NULL DEFAULT ''"},
	{"screen_info", "TEXT NOT NULL DEFAULT ''"},
	{"client_tz", "TEXT NOT NULL DEFAULT ''"},
	{"feedback_score", "INTEGER NOT NULL DEFAULT 0"},
	{"feedback_note", "TEXT NOT NULL DEFAULT ''"},
}

func openPostgres(dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 PostgreSQL 失败: %w", err)
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接 PostgreSQL 失败: %w", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS records (
		id BIGSERIAL PRIMARY KEY,
		created_at TEXT NOT NULL,
		record_type TEXT NOT NULL,
		type_label TEXT NOT NULL,
		summary TEXT NOT NULL,
		input_json TEXT NOT NULL,
		result_summary TEXT NOT NULL DEFAULT '',
		ai_reply TEXT NOT NULL DEFAULT '',
		ip TEXT NOT NULL DEFAULT '',
		browser TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		referer TEXT NOT NULL DEFAULT '',
		accept_lang TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_records_created_at ON records(created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_records_type ON records(record_type);
	CREATE INDEX IF NOT EXISTS idx_records_ip ON records(ip);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("初始化 PostgreSQL 数据表失败: %w", err)
	}
	for _, col := range extraColumns {
		_, _ = db.Exec(fmt.Sprintf(`ALTER TABLE records ADD COLUMN IF NOT EXISTS %s %s`, col.name, col.def))
	}
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_records_visitor ON records(visitor_id)`)
	st := &Store{db: db, isPostgres: true, label: "PostgreSQL (云端持久化)"}
	_ = st.initAccessLogSchema()
	return st, nil
}

func openSQLite(dbPath string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	db.SetMaxOpenConns(1)

	schema := `
	PRAGMA journal_mode=WAL;
	CREATE TABLE IF NOT EXISTS records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		created_at TEXT NOT NULL,
		record_type TEXT NOT NULL,
		type_label TEXT NOT NULL,
		summary TEXT NOT NULL,
		input_json TEXT NOT NULL,
		result_summary TEXT NOT NULL DEFAULT '',
		ai_reply TEXT NOT NULL DEFAULT '',
		ip TEXT NOT NULL DEFAULT '',
		browser TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		referer TEXT NOT NULL DEFAULT '',
		accept_lang TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_records_created_at ON records(created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_records_type ON records(record_type);
	CREATE INDEX IF NOT EXISTS idx_records_ip ON records(ip);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("初始化 SQLite 数据表失败: %w", err)
	}
	for _, col := range extraColumns {
		_, _ = db.Exec(fmt.Sprintf(`ALTER TABLE records ADD COLUMN %s %s`, col.name, col.def))
	}
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_records_visitor ON records(visitor_id)`)
	st := &Store{db: db, isPostgres: false, label: "SQLite (" + dbPath + ")"}
	_ = st.initAccessLogSchema()
	return st, nil
}

func (s *Store) DriverLabel() string {
	if s == nil {
		return "未启用"
	}
	return s.label
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) rebind(query string) string {
	if !s.isPostgres {
		return query
	}
	var sb strings.Builder
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			sb.WriteByte('$')
			sb.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			sb.WriteByte(query[i])
		}
	}
	return sb.String()
}

func (s *Store) InsertRecord(r Record) (int64, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	if r.CreatedAt == "" {
		r.CreatedAt = time.Now().In(cstLoc).Format("2006-01-02 15:04:05")
	}
	baseSQL := `
		INSERT INTO records (
			created_at, record_type, type_label,
			user_name, user_gender, user_age, birth_solar, birth_lunar, zodiac,
			summary, input_json, result_summary, ai_reply,
			ai_model, ai_status, ai_duration_ms, ai_chars,
			ip, ip_location, source, visitor_id, screen_info, client_tz,
			browser, user_agent, referer, accept_lang
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	args := []any{
		r.CreatedAt, r.RecordType, r.TypeLabel,
		r.UserName, r.UserGender, r.UserAge, r.BirthSolar, r.BirthLunar, r.Zodiac,
		r.Summary, r.InputJSON, r.ResultSummary, r.AIReply,
		r.AIModel, r.AIStatus, r.AIDurationMs, r.AIChars,
		r.IP, r.IPLocation, r.Source, r.VisitorID, r.ScreenInfo, r.ClientTZ,
		r.Browser, r.UserAgent, r.Referer, r.AcceptLang,
	}

	if s.isPostgres {
		var id int64
		err := s.db.QueryRow(s.rebind(baseSQL+" RETURNING id"), args...).Scan(&id)
		return id, err
	}

	res, err := s.db.Exec(baseSQL, args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateAIMetrics(id int64, reply, model, status string, durationMs int64, chars int) error {
	if s == nil || s.db == nil || id <= 0 {
		return nil
	}
	_, err := s.db.Exec(
		s.rebind(`UPDATE records SET ai_reply = ?, ai_model = ?, ai_status = ?, ai_duration_ms = ?, ai_chars = ? WHERE id = ?`),
		reply, model, status, durationMs, chars, id,
	)
	return err
}

func (s *Store) UpdateIPLocation(id int64, loc string) error {
	if s == nil || s.db == nil || id <= 0 || strings.TrimSpace(loc) == "" {
		return nil
	}
	_, err := s.db.Exec(s.rebind(`UPDATE records SET ip_location = ? WHERE id = ?`), loc, id)
	return err
}

func (s *Store) UpdateFeedback(id int64, score int, note string) error {
	if s == nil || s.db == nil || id <= 0 {
		return nil
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 200 {
		note = string([]rune(note)[:200])
	}
	_, err := s.db.Exec(s.rebind(`UPDATE records SET feedback_score = ?, feedback_note = ? WHERE id = ?`), score, note, id)
	return err
}

func (s *Store) DeleteRecord(id int64) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(s.rebind(`DELETE FROM records WHERE id = ?`), id)
	return err
}

func (s *Store) DeleteRecords(ids []int64) (int64, error) {
	if s == nil || s.db == nil || len(ids) == 0 {
		return 0, nil
	}
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	if len(args) == 0 {
		return 0, nil
	}
	query := fmt.Sprintf(`DELETE FROM records WHERE id IN (%s)`, strings.Join(placeholders, ","))
	res, err := s.db.Exec(s.rebind(query), args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (s *Store) GetStats() (*Stats, error) {
	st := &Stats{ByType: map[string]int{}}
	if s == nil || s.db == nil {
		return st, nil
	}
	todayPrefix := time.Now().In(cstLoc).Format("2006-01-02") + "%"
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE record_type NOT IN ('pageview','export','copy')`).Scan(&st.TotalCount)
	_ = s.db.QueryRow(s.rebind(`SELECT COUNT(*) FROM records WHERE record_type NOT IN ('pageview','export','copy') AND created_at LIKE ?`), todayPrefix).Scan(&st.TodayCount)
	_ = s.db.QueryRow(`SELECT COUNT(DISTINCT CASE WHEN visitor_id != '' THEN visitor_id ELSE ip END) FROM records WHERE visitor_id != '' OR ip != ''`).Scan(&st.UniqueVisitors)
	_ = s.db.QueryRow(s.rebind(`SELECT COUNT(*) FROM records WHERE record_type = 'pageview' AND created_at LIKE ?`), todayPrefix).Scan(&st.TodayPV)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE record_type IN ('export','copy')`).Scan(&st.TotalExports)

	rows, err := s.db.Query(`SELECT type_label, COUNT(*) FROM records WHERE record_type NOT IN ('pageview','export','copy') GROUP BY type_label`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var label string
			var cnt int
			if rows.Scan(&label, &cnt) == nil {
				st.ByType[label] = cnt
			}
		}
	}

	// AI 成功率与平均耗时
	var aiTotal, aiOk int
	var avgMs float64
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE ai_status IN ('成功','失败','限流')`).Scan(&aiTotal)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE ai_status = '成功'`).Scan(&aiOk)
	_ = s.db.QueryRow(`SELECT COALESCE(AVG(ai_duration_ms), 0) FROM records WHERE ai_status = '成功' AND ai_duration_ms > 0`).Scan(&avgMs)
	if aiTotal > 0 {
		st.AISuccessRate = (aiOk * 100) / aiTotal
	} else {
		st.AISuccessRate = 100
	}
	st.AvgAIMs = int64(avgMs)

	// 用户满意度统计
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE feedback_score > 0`).Scan(&st.FeedbackTotal)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE feedback_score IN (1, 2)`).Scan(&st.FeedbackGood)

	// 近 7 日测算与访问趋势（合并为 1 条聚合 SQL，将云库往返从 14 次降至 1 次）
	now := time.Now().In(cstLoc)
	startDay := now.AddDate(0, 0, -6).Format("2006-01-02")
	trendMap := make(map[string]DailyPoint, 7)
	tRows, err := s.db.Query(s.rebind(`
		SELECT SUBSTR(created_at, 1, 10) AS d,
		       SUM(CASE WHEN record_type NOT IN ('pageview','export','copy') THEN 1 ELSE 0 END) AS r_cnt,
		       SUM(CASE WHEN record_type = 'pageview' THEN 1 ELSE 0 END) AS p_cnt
		FROM records
		WHERE created_at >= ?
		GROUP BY SUBSTR(created_at, 1, 10)
	`), startDay)
	if err == nil {
		defer tRows.Close()
		for tRows.Next() {
			var day string
			var rCnt, pCnt int
			if tRows.Scan(&day, &rCnt, &pCnt) == nil {
				trendMap[day] = DailyPoint{Readings: rCnt, PV: pCnt}
			}
		}
	}
	st.DailyTrend = make([]DailyPoint, 0, 7)
	for i := 6; i >= 0; i-- {
		d := now.AddDate(0, 0, -i)
		key := d.Format("2006-01-02")
		pt := trendMap[key]
		pt.Date = d.Format("01-02")
		st.DailyTrend = append(st.DailyTrend, pt)
	}

	// 推广渠道排行 Top 5
	srcRows, err := s.db.Query(`SELECT CASE WHEN source = '' THEN '自然流量' ELSE source END AS src, COUNT(*) AS cnt FROM records WHERE record_type NOT IN ('pageview','export','copy') GROUP BY src ORDER BY cnt DESC LIMIT 5`)
	if err == nil {
		defer srcRows.Close()
		for srcRows.Next() {
			var ss SourceStat
			if srcRows.Scan(&ss.Source, &ss.Count) == nil {
				st.TopSources = append(st.TopSources, ss)
			}
		}
	}

	return st, nil
}

func (s *Store) QueryRecords(f QueryFilter) ([]Record, int, error) {
	if s == nil || s.db == nil {
		return nil, 0, nil
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 5000 {
		limit = 5000
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	var conds []string
	var args []any

	rt := strings.TrimSpace(f.RecordType)
	switch rt {
	case "", "all":
		// 全部
	case "readings_only":
		conds = append(conds, "record_type NOT IN ('pageview','export','copy')")
	default:
		conds = append(conds, "record_type = ?")
		args = append(args, rt)
	}

	if st := strings.TrimSpace(f.AIStatus); st != "" && st != "all" {
		conds = append(conds, "ai_status = ?")
		args = append(args, st)
	}

	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		conds = append(conds, `(
			user_name LIKE ? OR user_gender LIKE ? OR user_age LIKE ? OR
			birth_solar LIKE ? OR birth_lunar LIKE ? OR zodiac LIKE ? OR
			summary LIKE ? OR input_json LIKE ? OR ip LIKE ? OR
			ip_location LIKE ? OR source LIKE ? OR visitor_id LIKE ? OR browser LIKE ?
		)`)
		for i := 0; i < 13; i++ {
			args = append(args, like)
		}
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	_ = s.db.QueryRow(s.rebind("SELECT COUNT(*) FROM records"+where), args...).Scan(&total)

	query := `SELECT
		id, created_at, record_type, type_label,
		user_name, user_gender, user_age, birth_solar, birth_lunar, zodiac,
		summary, input_json, result_summary, ai_reply,
		ai_model, ai_status, ai_duration_ms, ai_chars,
		ip, ip_location, source, visitor_id, screen_info, client_tz,
		browser, user_agent, referer, accept_lang, feedback_score, feedback_note
		FROM records` + where + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	qArgs := append(append([]any{}, args...), limit, offset)

	rows, err := s.db.Query(s.rebind(query), qArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]Record, 0, limit)
	for rows.Next() {
		var r Record
		if err := rows.Scan(
			&r.ID, &r.CreatedAt, &r.RecordType, &r.TypeLabel,
			&r.UserName, &r.UserGender, &r.UserAge, &r.BirthSolar, &r.BirthLunar, &r.Zodiac,
			&r.Summary, &r.InputJSON, &r.ResultSummary, &r.AIReply,
			&r.AIModel, &r.AIStatus, &r.AIDurationMs, &r.AIChars,
			&r.IP, &r.IPLocation, &r.Source, &r.VisitorID, &r.ScreenInfo, &r.ClientTZ,
			&r.Browser, &r.UserAgent, &r.Referer, &r.AcceptLang, &r.FeedbackScore, &r.FeedbackNote,
		); err != nil {
			continue
		}
		list = append(list, r)
	}
	return list, total, nil
}

// ParseBrowser 轻量解析 User-Agent 为直观的「浏览器 · 系统」标签
func ParseBrowser(ua string) string {
	u := strings.ToLower(ua)
	if u == "" {
		return "未知客户端"
	}
	browser := "其他浏览器"
	switch {
	case strings.Contains(u, "micromessenger"):
		browser = "微信内置"
	case strings.Contains(u, "qq/"):
		browser = "QQ内置"
	case strings.Contains(u, "edg/"):
		browser = "Edge"
	case strings.Contains(u, "chrome/") || strings.Contains(u, "crios/"):
		browser = "Chrome"
	case strings.Contains(u, "firefox/"):
		browser = "Firefox"
	case strings.Contains(u, "safari/") && !strings.Contains(u, "chrome"):
		browser = "Safari"
	case strings.Contains(u, "curl"):
		browser = "curl"
	}

	osName := "未知系统"
	switch {
	case strings.Contains(u, "iphone") || strings.Contains(u, "ipad"):
		osName = "iOS"
	case strings.Contains(u, "android"):
		osName = "Android"
	case strings.Contains(u, "windows"):
		osName = "Windows"
	case strings.Contains(u, "mac os x") || strings.Contains(u, "macintosh"):
		osName = "macOS"
	case strings.Contains(u, "linux"):
		osName = "Linux"
	}
	return browser + " · " + osName
}


// GetRecordReply 按记录 ID 查询已落库的 AI 解读文本与状态（用于移动端 SSE 断线后无损续读）
func (s *Store) GetRecordReply(id int64) (string, string, error) {
	if s == nil || s.db == nil || id <= 0 {
		return "", "", fmt.Errorf("invalid record id")
	}
	var reply, status string
	err := s.db.QueryRow(s.rebind(`SELECT COALESCE(ai_reply,''), COALESCE(ai_status,'') FROM records WHERE id = ?`), id).Scan(&reply, &status)
	if err != nil {
		return "", "", err
	}
	return reply, status, nil
}
