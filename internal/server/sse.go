package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fortune-master/internal/llm"
)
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

	if recID > 0 {
		sendEvent("meta", map[string]any{"rec_id": recID})
	}
	if initEvent != "" && initPayload != nil {
		sendEvent(initEvent, initPayload)
	}

	replayCached := func(cachedReply, cachedModel string) {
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
	}

	// 对确定性排盘（八字精批/缘分合盘/十二星座）启用 30 分钟短时缓存 + singleflight 并发去重，避免相同命盘重复扣费
	cacheKey := ""
	var releaseFlight func()
	if s.aiCache != nil && (initEvent == "chart" || initEvent == "hepan" || initEvent == "constellation") {
		cacheKey = makeCacheKey(initEvent, messages)
		if cachedReply, cachedModel, hit := s.aiCache.Get(cacheKey); hit {
			replayCached(cachedReply, cachedModel)
			return
		}
		release, leader := s.aiCache.AcquireFlight(r.Context(), cacheKey)
		if !leader {
			if cachedReply, cachedModel, hit := s.aiCache.Get(cacheKey); hit {
				replayCached(cachedReply, cachedModel)
				return
			}
		} else {
			releaseFlight = release
			defer releaseFlight()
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
