package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var cstLoc = time.FixedZone("CST", 8*3600)

// Record 单条用户测算/追问记录
type Record struct {
	ID            int64  `json:"id"`
	CreatedAt     string `json:"created_at"`
	RecordType    string `json:"record_type"`
	TypeLabel     string `json:"type_label"`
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
	TotalCount   int            `json:"total_count"`
	TodayCount   int            `json:"today_count"`
	UniqueIPs    int            `json:"unique_ips"`
	ByType       map[string]int `json:"by_type"`
}

// Store SQLite 存储管理器
type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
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
	db.SetMaxOpenConns(1) // SQLite 写并发采用单连接最稳定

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
		return nil, fmt.Errorf("初始化数据表失败: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) InsertRecord(r Record) (int64, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	if r.CreatedAt == "" {
		r.CreatedAt = time.Now().In(cstLoc).Format("2006-01-02 15:04:05")
	}
	res, err := s.db.Exec(`
		INSERT INTO records (created_at, record_type, type_label, summary, input_json, result_summary, ai_reply, ip, browser, user_agent, referer, accept_lang)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.CreatedAt, r.RecordType, r.TypeLabel, r.Summary, r.InputJSON, r.ResultSummary, r.AIReply,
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
	_, err := s.db.Exec(`UPDATE records SET ai_reply = ? WHERE id = ?`, reply, id)
	return err
}

func (s *Store) DeleteRecord(id int64) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM records WHERE id = ?`, id)
	return err
}

func (s *Store) GetStats() (*Stats, error) {
	st := &Stats{ByType: map[string]int{}}
	if s == nil || s.db == nil {
		return st, nil
	}
	todayPrefix := time.Now().In(cstLoc).Format("2006-01-02") + "%"
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&st.TotalCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM records WHERE created_at LIKE ?`, todayPrefix).Scan(&st.TodayCount)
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
		conds = append(conds, "(summary LIKE ? OR input_json LIKE ? OR ip LIKE ? OR browser LIKE ? OR result_summary LIKE ?)")
		args = append(args, like, like, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM records"+where, args...).Scan(&total)

	query := `SELECT id, created_at, record_type, type_label, summary, input_json, result_summary, ai_reply, ip, browser, user_agent, referer, accept_lang
		FROM records` + where + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	qArgs := append(append([]any{}, args...), limit, offset)

	rows, err := s.db.Query(query, qArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]Record, 0, limit)
	for rows.Next() {
		var r Record
		if err := rows.Scan(
			&r.ID, &r.CreatedAt, &r.RecordType, &r.TypeLabel, &r.Summary,
			&r.InputJSON, &r.ResultSummary, &r.AIReply,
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
