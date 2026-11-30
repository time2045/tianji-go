package store

import (
	"fmt"
	"strings"
	"time"
)

// AccessLog 单条 HTTP 访问请求日志
type AccessLog struct {
	ID         int64  `json:"id"`
	CreatedAt  string `json:"created_at"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	Query      string `json:"query"`
	StatusCode int    `json:"status_code"`
	DurationMs int64  `json:"duration_ms"`
	IP         string `json:"ip"`
	IPLocation string `json:"ip_location"`
	Browser    string `json:"browser"`
	UserAgent  string `json:"user_agent"`
	Referer    string `json:"referer"`
	VisitorID  string `json:"visitor_id"`
	Source     string `json:"source"`
	IsBot      int    `json:"is_bot"`    // 0=真实用户，1=探针/定时程序/爬虫
	BotLabel   string `json:"bot_label"` // 如 "健康检查" / "定时探针" / "爬虫脚本" / ""
}

// AccessLogFilter 访问日志查询过滤条件
type AccessLogFilter struct {
	BotMode string // all | human | bot
	Keyword string
	Limit   int
	Offset  int
}

// AccessLogStats 访问日志顶部汇总统计
type AccessLogStats struct {
	TotalCount      int   `json:"total_count"`
	TodayHumanCount int   `json:"today_human_count"`
	TodayBotCount   int   `json:"today_bot_count"`
	AvgDurationMs   int64 `json:"avg_duration_ms"`
}

func (s *Store) initAccessLogSchema() error {
	if s == nil || s.db == nil {
		return nil
	}
	idCol := "INTEGER PRIMARY KEY AUTOINCREMENT"
	if s.isPostgres {
		idCol = "BIGSERIAL PRIMARY KEY"
	}
	schema := fmt.Sprintf(`
	CREATE TABLE IF NOT EXISTS access_logs (
		id %s,
		created_at TEXT NOT NULL,
		method TEXT NOT NULL,
		path TEXT NOT NULL,
		query TEXT NOT NULL DEFAULT '',
		status_code INTEGER NOT NULL DEFAULT 200,
		duration_ms BIGINT NOT NULL DEFAULT 0,
		ip TEXT NOT NULL DEFAULT '',
		ip_location TEXT NOT NULL DEFAULT '',
		browser TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		referer TEXT NOT NULL DEFAULT '',
		visitor_id TEXT NOT NULL DEFAULT '',
		source TEXT NOT NULL DEFAULT '',
		is_bot INTEGER NOT NULL DEFAULT 0,
		bot_label TEXT NOT NULL DEFAULT ''
	);
	CREATE INDEX IF NOT EXISTS idx_access_logs_created_at ON access_logs(created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_access_logs_is_bot ON access_logs(is_bot);
	CREATE INDEX IF NOT EXISTS idx_access_logs_ip ON access_logs(ip);
	`, idCol)
	_, err := s.db.Exec(schema)
	return err
}

// BatchInsertAccessLogs 异步批量写入多条访问日志（使用事务，极大降低远程云库 RTT）
func (s *Store) BatchInsertAccessLogs(logs []AccessLog) error {
	if s == nil || s.db == nil || len(logs) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	stmtSQL := s.rebind(`INSERT INTO access_logs (
		created_at, method, path, query, status_code, duration_ms,
		ip, ip_location, browser, user_agent, referer, visitor_id, source,
		is_bot, bot_label
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)

	stmt, err := tx.Prepare(stmtSQL)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, l := range logs {
		if l.CreatedAt == "" {
			l.CreatedAt = time.Now().In(cstLoc).Format("2006-01-02 15:04:05")
		}
		if _, err = stmt.Exec(
			l.CreatedAt, l.Method, l.Path, l.Query, l.StatusCode, l.DurationMs,
			l.IP, l.IPLocation, l.Browser, l.UserAgent, l.Referer, l.VisitorID, l.Source,
			l.IsBot, l.BotLabel,
		); err != nil {
			return err
		}
	}
	err = tx.Commit()
	return err
}

// GetAccessLogStats 统计访问日志汇总数据
func (s *Store) GetAccessLogStats() (*AccessLogStats, error) {
	st := &AccessLogStats{}
	if s == nil || s.db == nil {
		return st, nil
	}
	todayPrefix := time.Now().In(cstLoc).Format("2006-01-02") + "%"
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM access_logs`).Scan(&st.TotalCount)
	_ = s.db.QueryRow(s.rebind(`SELECT COUNT(*) FROM access_logs WHERE is_bot = 0 AND created_at LIKE ?`), todayPrefix).Scan(&st.TodayHumanCount)
	_ = s.db.QueryRow(s.rebind(`SELECT COUNT(*) FROM access_logs WHERE is_bot = 1 AND created_at LIKE ?`), todayPrefix).Scan(&st.TodayBotCount)
	var avg float64
	_ = s.db.QueryRow(s.rebind(`SELECT COALESCE(AVG(duration_ms), 0) FROM access_logs WHERE created_at LIKE ?`), todayPrefix).Scan(&avg)
	st.AvgDurationMs = int64(avg)
	return st, nil
}

// QueryAccessLogs 分页查询访问日志
func (s *Store) QueryAccessLogs(f AccessLogFilter) ([]AccessLog, int, error) {
	if s == nil || s.db == nil {
		return nil, 0, nil
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 200 {
		limit = 200
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	var conds []string
	var args []any

	switch strings.TrimSpace(f.BotMode) {
	case "human":
		conds = append(conds, "is_bot = 0")
	case "bot":
		conds = append(conds, "is_bot = 1")
	}

	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		conds = append(conds, `(
			path LIKE ? OR query LIKE ? OR ip LIKE ? OR ip_location LIKE ? OR
			browser LIKE ? OR user_agent LIKE ? OR source LIKE ? OR visitor_id LIKE ? OR bot_label LIKE ?
		)`)
		for i := 0; i < 9; i++ {
			args = append(args, like)
		}
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	_ = s.db.QueryRow(s.rebind("SELECT COUNT(*) FROM access_logs"+where), args...).Scan(&total)

	query := `SELECT
		id, created_at, method, path, query, status_code, duration_ms,
		ip, ip_location, browser, user_agent, referer, visitor_id, source,
		is_bot, bot_label
		FROM access_logs` + where + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	qArgs := append(append([]any{}, args...), limit, offset)

	rows, err := s.db.Query(s.rebind(query), qArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]AccessLog, 0, limit)
	for rows.Next() {
		var l AccessLog
		if err := rows.Scan(
			&l.ID, &l.CreatedAt, &l.Method, &l.Path, &l.Query, &l.StatusCode, &l.DurationMs,
			&l.IP, &l.IPLocation, &l.Browser, &l.UserAgent, &l.Referer, &l.VisitorID, &l.Source,
			&l.IsBot, &l.BotLabel,
		); err != nil {
			continue
		}
		list = append(list, l)
	}
	return list, total, nil
}

// DeleteAccessLogs 批量删除访问日志
func (s *Store) DeleteAccessLogs(ids []int64) (int64, error) {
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
	query := fmt.Sprintf(`DELETE FROM access_logs WHERE id IN (%s)`, strings.Join(placeholders, ","))
	res, err := s.db.Exec(s.rebind(query), args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// CleanupOldAccessLogs 清理 N 天前的旧访问日志，防止免费云库空间膨胀
func (s *Store) CleanupOldAccessLogs(retainDays int) error {
	if s == nil || s.db == nil || retainDays <= 0 {
		return nil
	}
	cutoff := time.Now().In(cstLoc).AddDate(0, 0, -retainDays).Format("2006-01-02 15:04:05")
	_, err := s.db.Exec(s.rebind(`DELETE FROM access_logs WHERE created_at < ?`), cutoff)
	return err
}
