package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"fortune-master/internal/config"
	"fortune-master/internal/store"
)

func newTestServer(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(dbPath, "")
	if err != nil {
		t.Fatalf("open sqlite store failed: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	cfg := &config.Config{
		Port:            "0",
		AdminUsername:   "admin",
		AdminPassword:   "secret-pass-123",
		RateLimitPerMin: 60,
		RateLimitPerDay: 500,
	}
	mockFS := fstest.MapFS{
		"index.html":        {Data: []byte(`<html><head></head><body><script src="/js/ui-widgets.js"></script><script src="/js/app.js"></script></body></html>`)},
		"js/ui-widgets.js":  {Data: []byte(`console.log("ok");`)},
		"js/app.js":         {Data: []byte(`console.log("app");`)},
	}
	srv := New(cfg, st, mockFS)
	t.Cleanup(func() { srv.Shutdown() })
	return srv, srv.Routes()
}

func postJSON(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndStaticImmutableCache(t *testing.T) {
	_, h := newTestServer(t)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected health response: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 验证带版本指纹的静态资源携带 immutable 强缓存
	recJS := httptest.NewRecorder()
	h.ServeHTTP(recJS, httptest.NewRequest(http.MethodGet, "/js/app.js?v=abc123", nil))
	if recJS.Code != http.StatusOK {
		t.Fatalf("expected 200 for static js, got %d", recJS.Code)
	}
	if !strings.Contains(recJS.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected immutable Cache-Control, got %q", recJS.Header().Get("Cache-Control"))
	}
}

func TestCoreFunAndBaziAPIs(t *testing.T) {
	_, h := newTestServer(t)

	// 八字排盘（含真太阳时）
	rec := postJSON(t, h, "/api/bazi/chart", map[string]any{
		"name": "测试者", "gender": "female", "calendar_type": "solar",
		"year": 1998, "month": 8, "day": 16, "hour": 10, "city": "成都",
	})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "真太阳时") {
		t.Fatalf("bazi chart failed: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 多号 PK 选优
	recCmp := postJSON(t, h, "/api/fun/number-compare", map[string]any{
		"category": "phone",
		"values":   []string{"13800138000", "13913681988"},
		"wish_elem": "水",
	})
	if recCmp.Code != http.StatusOK || !strings.Contains(recCmp.Body.String(), `"best"`) {
		t.Fatalf("number compare failed: code=%d body=%s", recCmp.Code, recCmp.Body.String())
	}

	// 双人二十七宿关系
	recXiu := postJSON(t, h, "/api/fun/xiu-relation", map[string]any{
		"name_a": "甲", "year_a": 1998, "month_a": 8, "day_a": 16,
		"name_b": "乙", "year_b": 1999, "month_b": 10, "day_b": 6,
	})
	if recXiu.Code != http.StatusOK || !strings.Contains(recXiu.Body.String(), `"relation_type"`) {
		t.Fatalf("xiu relation failed: code=%d body=%s", recXiu.Code, recXiu.Body.String())
	}
}

func TestStatelessHMACAdminAuthAndLockout(t *testing.T) {
	srv1, h1 := newTestServer(t)

	// 正确登录签发 HMAC Token
	rec := postJSON(t, h1, "/api/admin/login", map[string]any{
		"username": "admin", "password": "secret-pass-123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		OK    bool   `json:"ok"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &loginResp)
	if !loginResp.OK || !strings.HasPrefix(loginResp.Token, "v1.") {
		t.Fatalf("unexpected token: %+v", loginResp)
	}

	// 模拟服务重启：新实例 srv2 共享相同管理员配置，应无缝通过无状态 Token 校验
	srv2, h2 := newTestServer(t)
	_ = srv1
	_ = srv2
	reqAuth := httptest.NewRequest(http.MethodGet, "/api/admin/records", nil)
	reqAuth.Header.Set("Authorization", "Bearer "+loginResp.Token)
	recAuth := httptest.NewRecorder()
	h2.ServeHTTP(recAuth, reqAuth)
	if recAuth.Code != http.StatusOK {
		t.Fatalf("stateless token should survive restart, got %d", recAuth.Code)
	}

	// 连续输错 5 次触发锁定
	for i := 0; i < 5; i++ {
		r := postJSON(t, h1, "/api/admin/login", map[string]any{"username": "admin", "password": "wrong"})
		if i < 4 && r.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d expected 401, got %d", i+1, r.Code)
		}
		if i == 4 && r.Code != http.StatusTooManyRequests {
			t.Fatalf("attempt 5 expected 429 lockout, got %d", r.Code)
		}
	}
}

func TestSafeCSVCellAndSingleflightCache(t *testing.T) {
	if got := safeCSVCell("=SUM(A1:A2)"); !strings.HasPrefix(got, "'") {
		t.Fatalf("expected formula prefix guard, got %q", got)
	}
	if got := safeCSVCell("普通文本"); got != "普通文本" {
		t.Fatalf("unexpected change on normal cell: %q", got)
	}

	cache := newAIResultCache(10, time.Minute)
	release, leader := cache.AcquireFlight(context.Background(), "k1")
	if !leader {
		t.Fatalf("first caller should be leader")
	}

	var wg sync.WaitGroup
	wg.Add(1)
	followerHit := false
	go func() {
		defer wg.Done()
		_, isLeader := cache.AcquireFlight(context.Background(), "k1")
		if !isLeader {
			if reply, _, ok := cache.Get("k1"); ok && reply == "命盘解读正文" {
				followerHit = true
			}
		}
	}()

	time.Sleep(30 * time.Millisecond)
	cache.Set("k1", "命盘解读正文", "deepseek")
	release()
	wg.Wait()

	if !followerHit {
		t.Fatalf("expected concurrent follower to reuse cached reply without duplicate LLM call")
	}
}
