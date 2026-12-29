package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fortune-master/internal/store"
)
func (s *Server) adminSigningKey() []byte {
	sum := sha256.Sum256([]byte(s.cfg.AdminUsername + ":" + s.cfg.AdminPassword + ":guanxingge-admin-v1"))
	return sum[:]
}

// signAdminToken 签发无状态 HMAC-SHA256 管理员 Token（Render 重启后 24h 内免重新登录）
func (s *Server) signAdminToken(exp time.Time) string {
	payload := fmt.Sprintf("v1.%d", exp.Unix())
	mac := hmac.New(sha256.New, s.adminSigningKey())
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return payload + "." + sig
}

func (s *Server) verifyAdminToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != "v1" {
		return false
	}
	expUnix, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > expUnix {
		return false
	}
	payload := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, s.adminSigningKey())
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expected)) != 1 {
		return false
	}
	s.authMu.RLock()
	_, revoked := s.sessions[token]
	s.authMu.RUnlock()
	return !revoked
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
	token := s.signAdminToken(now.Add(24 * time.Hour))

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
		s.sessions[token] = time.Now().Add(24 * time.Hour) // 记录至登出撤销黑名单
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
	return s.verifyAdminToken(token)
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

