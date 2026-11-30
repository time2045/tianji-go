package llm

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrNotConfigured = errors.New("未配置大模型 API Key，请在 .env 或环境变量中设置 LLM_API_KEY")

// Message OpenAI Chat Completions 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client OpenAI 兼容流式客户端
type Client struct {
	baseURL    string
	apiKey     string
	model      string
	proxyURL   string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey, model, proxyRaw string) *Client {
	dialer := &net.Dialer{
		Timeout:   20 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	proxyFunc := http.ProxyFromEnvironment
	if strings.TrimSpace(proxyRaw) != "" {
		if u, err := url.Parse(strings.TrimSpace(proxyRaw)); err == nil {
			proxyFunc = http.ProxyURL(u)
		}
	}

	transport := &http.Transport{
		Proxy: proxyFunc,
		// 优先 IPv4 连接，避免国内网络访问海外站时 IPv6 挂起导致 TLS handshake timeout
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := dialer.DialContext(ctx, "tcp4", addr)
			if err != nil {
				return dialer.DialContext(ctx, network, addr)
			}
			return conn, nil
		},
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: 90 * time.Second,
		ExpectContinueTimeout: 2 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		ForceAttemptHTTP2:     false,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		apiKey:   apiKey,
		model:    model,
		proxyURL: strings.TrimSpace(proxyRaw),
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   240 * time.Second,
		},
	}
}

func (c *Client) IsConfigured() bool {
	return strings.TrimSpace(c.apiKey) != ""
}

func (c *Client) Model() string {
	return c.model
}

func (c *Client) ProxyURL() string {
	return c.proxyURL
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature"`
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// StreamCallbacks 流式回调钩子
type StreamCallbacks struct {
	OnConnected func()
	OnReasoning func(delta string) error
	OnDelta     func(delta string) error
}

// StreamChat 以流式方式调用 OpenAI 兼容接口
func (c *Client) StreamChat(ctx context.Context, messages []Message, cb StreamCallbacks) error {
	if !c.IsConfigured() {
		return ErrNotConfigured
	}

	endpoint := c.baseURL + "/chat/completions"
	reqBody := chatRequest{
		Model:       c.model,
		Messages:    messages,
		Stream:      true,
		Temperature: 0.75,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("构造请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("请求大模型接口失败: %w（若需代理请在 .env 中配置 LLM_PROXY）", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("大模型接口返回错误 (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	if cb.OnConnected != nil {
		cb.OnConnected()
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}

		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return fmt.Errorf("大模型返回错误: %s", chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta
		if delta.ReasoningContent != "" && cb.OnReasoning != nil {
			if err := cb.OnReasoning(delta.ReasoningContent); err != nil {
				return err
			}
		}
		if delta.Content != "" && cb.OnDelta != nil {
			if err := cb.OnDelta(delta.Content); err != nil {
				return err
			}
		}
	}

	if err := scanner.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("读取流式响应中断: %w", err)
	}
	return nil
}

func isRetryableErr(err error) bool {
	if err == nil || errors.Is(err, ErrNotConfigured) || errors.Is(err, context.Canceled) {
		return false
	}
	low := strings.ToLower(err.Error())
	for _, kw := range []string{"(503)", "(502)", "(504)", "(429)", "(500)", "service_busy", "overloaded", "timeout", "eof", "connection reset"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

// StreamChatWithFallback 自动静默重试一次，若仍失败且配置了备用模型则无缝切换容灾（仅在尚未吐出正文前触发，绝不拼接半截内容）
func (c *Client) StreamChatWithFallback(ctx context.Context, fallback *Client, messages []Message, cb StreamCallbacks) (string, error) {
	hasOutput := false
	wrapCB := StreamCallbacks{
		OnConnected: cb.OnConnected,
		OnReasoning: func(delta string) error {
			hasOutput = true
			if cb.OnReasoning != nil {
				return cb.OnReasoning(delta)
			}
			return nil
		},
		OnDelta: func(delta string) error {
			hasOutput = true
			if cb.OnDelta != nil {
				return cb.OnDelta(delta)
			}
			return nil
		},
	}

	err := c.StreamChat(ctx, messages, wrapCB)
	if err == nil {
		return c.model, nil
	}

	// 仅在尚未向用户输出任何内容且属于上游瞬时故障时静默重试一次
	if !hasOutput && isRetryableErr(err) {
		select {
		case <-ctx.Done():
			return c.model, ctx.Err()
		case <-time.After(1100 * time.Millisecond):
		}
		err = c.StreamChat(ctx, messages, wrapCB)
		if err == nil {
			return c.model, nil
		}
	}

	// 主模型依然失败且尚未吐出正文，尝试切换至备用容灾模型
	if !hasOutput && fallback != nil && fallback.IsConfigured() && isRetryableErr(err) {
		fbErr := fallback.StreamChat(ctx, messages, wrapCB)
		if fbErr == nil {
			return fallback.model + " (容灾)", nil
		}
		return fallback.model, fmt.Errorf("主模型(%v)及备用模型(%v)均不可用", err, fbErr)
	}

	return c.model, err
}
