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

// Record 单条用户测算/追问完整记录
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
	IP            string `json:"ip"`
	Browser       string `json:"browser"`
	UserAgent     string `json:"user_agent"`
	Referer       string `json:"referer"`
	AcceptLang    string `json:"accept_lang"`
}

// Stats 后台总览统计
type Stats struct {
	TotalCount int            `json:"total_count"`
	TodayCount int            `json:"today_count"`
	UniqueIPs  int            `json:"unique_ips"`
	ByType     map[string]int `json:"by_type"`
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
		user_name TEXT NOT NULL DEFAULT '',
		user_gender TEXT NOT NULL DEFAULT '',
		user_age TEXT NOT NULL DEFAULT '',
		birth_solar TEXT NOT NULL DEFAULT '',
		birth_lunar TEXT NOT NULL DEFAULT '',
		zodiac TEXT NOT NULL DEFAULT '',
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
	ALTER TABLE records ADD COLUMN IF NOT EXISTS user_name TEXT NOT NULL DEFAULT '';
	ALTER TABLE records ADD COLUMN IF NOT EXISTS user_gender TEXT NOT NULL DEFAULT '';
	ALTER TABLE records ADD COLUMN IF NOT EXISTS user_age TEXT NOT NULL DEFAULT '';
	ALTER TABLE records ADD COLUMN IF NOT EXISTS birth_solar TEXT NOT NULL DEFAULT '';
	ALTER TABLE records ADD COLUMN IF NOT EXISTS birth_lunar TEXT NOT NULL DEFAULT '';
	ALTER TABLE records ADD COLUMN IF NOT EXISTS zodiac TEXT NOT NULL DEFAULT '';
	CREATE INDEX IF NOT EXISTS idx_records_created_at ON records(created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_records_type ON records(record_type);
	CREATE INDEX IF NOT EXISTS idx_records_ip ON records(ip);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("初始化 PostgreSQL 数据表失败: %w", err)
	}
	return &Store{db: db, isPostgres: true, label: "PostgreSQL (云端持久化)"}, nil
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
		user_name TEXT NOT NULL DEFAULT '',
		user_gender TEXT NOT NULL DEFAULT '',
		user_age TEXT NOT NULL DEFAULT '',
		birth_solar TEXT NOT NULL DEFAULT '',
		birth_lunar TEXT NOT NULL DEFAULT '',
		zodiac TEXT NOT NULL DEFAULT '',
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
	// 兼容旧版 SQLite 表平滑加字段（已存在则自动忽略）
	for _, col := range []string{"user_name", "user_gender", "user_age", "birth_solar", "birth_lunar", "zodiac"} {
		_, _ = db.Exec(fmt.Sprintf(`ALTER TABLE records ADD COLUMN %s TEXT NOT NULL DEFAULT ''`, col))
	}
	return &Store{db: db, isPostgres: false, label: "SQLite (" + dbPath + ")"}, nil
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
		INSERT INTO records (created_at, record_type, type_label, user_name, user_gender, user_age, birth_solar, birth_lunar, zodiac, summary, input_json, result_summary, ai_reply, ip, browser, user_agent, referer, accept_lang)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	if s.isPostgres {
		var id int64
		err := s.db.QueryRow(s.rebind(baseSQL+" RETURNING id"),
			r.CreatedAt, r.RecordType, r.TypeLabel,
			r.UserName, r.UserGender, r.UserAge, r.BirthSolar, r.BirthLunar, r.Zodiac,
			r.Summary, r.InputJSON, r.ResultSummary, r.AIReply,
			r.IP, r.Browser, r.UserAgent, r.Referer, r.AcceptLang,
		).Scan(&id)
		return id, err
	}

	res, err := s.db.Exec(baseSQL,
		r.CreatedAt, r.RecordType, r.TypeLabel,
		r.UserName, r.UserGender, r.UserAge, r.BirthSolar, r.BirthLunar, r.Zodiac,
		r.Summary, r.InputJSON, r.ResultSummary, r.AIReply,
		r.IP, r.Browser, r.UserAgent, r.Referer, r.AcceptLang,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateAIReply(id int64, reply string) error {
	if s == nil || s.db == nil || id <= 0 {
		return nil
	}
	_, err := s.db.Exec(s.rebind(`UPDATE records SET ai_reply = ? WHERE id = ?`), reply, id)
	return err
}

func (s *Store) DeleteRecord(id int64) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(s.rebind(`DELETE FROM records WHERE id = ?`), id)
	return err
}

func (s *Store) GetStats() (*Stats, error) {
	st := &Stats{ByType: map[string]int{}}
	if s == nil || s.db == nil {
		return st, nil
	}
	todayPrefix := time.Now().In(cstLoc).Format("2006-01-02") + "%"
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&st.TotalCount)
	_ = s.db.QueryRow(s.rebind(`SELECT COUNT(*) FROM records WHERE created_at LIKE ?`), todayPrefix).Scan(&st.TodayCount)
	_ = s.db.QueryRow(`SELECT COUNT(DISTINCT ip) FROM records WHERE ip != ''`).Scan(&st.UniqueIPs)

	rows, err := s.db.Query(`SELECT type_label, COUNT(*) FROM records GROUP BY type_label`)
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
	return st, nil
}

func (s *Store) QueryRecords(recordType, keyword string, limit, offset int) ([]Record, int, error) {
	if s == nil || s.db == nil {
		return nil, 0, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var conds []string
	var args []any
	if strings.TrimSpace(recordType) != "" && recordType != "all" {
		conds = append(conds, "record_type = ?")
		args = append(args, strings.TrimSpace(recordType))
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		conds = append(conds, "(user_name LIKE ? OR user_gender LIKE ? OR user_age LIKE ? OR birth_solar LIKE ? OR birth_lunar LIKE ? OR zodiac LIKE ? OR summary LIKE ? OR input_json LIKE ? OR ip LIKE ? OR browser LIKE ?)")
		args = append(args, like, like, like, like, like, like, like, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	_ = s.db.QueryRow(s.rebind("SELECT COUNT(*) FROM records"+where), args...).Scan(&total)

	query := `SELECT id, created_at, record_type, type_label, user_name, user_gender, user_age, birth_solar, birth_lunar, zodiac, summary, input_json, result_summary, ai_reply, ip, browser, user_agent, referer, accept_lang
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
			&r.IP, &r.Browser, &r.UserAgent, &r.Referer, &r.AcceptLang,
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
