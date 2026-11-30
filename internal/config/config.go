package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config 应用运行配置
type Config struct {
	Port               string
	LLMBaseURL         string
	LLMAPIKey          string
	LLMModel           string
	LLMProxy           string
	LLMFallbackBaseURL string
	LLMFallbackAPIKey  string
	LLMFallbackModel   string
	DatabaseURL        string
	DBPath             string
	AdminUsername      string
	AdminPassword      string
	RateLimitPerMin    int
	RateLimitPerDay    int
}

// Load 优先加载环境变量，同时兼容读取当前目录的 .env 文件
func Load() *Config {
	loadDotEnv(".env")

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "1901"
	}

	baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://api.deepseek.com/v1"
	}
	baseURL = strings.TrimRight(baseURL, "/")

	model := strings.TrimSpace(os.Getenv("LLM_MODEL"))
	if model == "" {
		model = "deepseek-chat"
	}

	dbPath := strings.TrimSpace(os.Getenv("DB_PATH"))
	if dbPath == "" {
		dbPath = "data/fortune.db"
	}

	adminUser := strings.TrimSpace(os.Getenv("ADMIN_USERNAME"))
	if adminUser == "" {
		adminUser = "admin"
	}

	adminPwd := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
	if adminPwd == "" {
		adminPwd = "admin1901"
	}

	ratePerMin := parseEnvInt("RATE_LIMIT_PER_MIN", 5)
	ratePerDay := parseEnvInt("RATE_LIMIT_PER_DAY", 30)

	fbBaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("LLM_FALLBACK_BASE_URL")), "/")
	fbAPIKey := strings.TrimSpace(os.Getenv("LLM_FALLBACK_API_KEY"))
	fbModel := strings.TrimSpace(os.Getenv("LLM_FALLBACK_MODEL"))
	if fbBaseURL == "" {
		fbBaseURL = baseURL
	}
	if fbModel == "" {
		fbModel = model
	}

	return &Config{
		Port:               port,
		LLMBaseURL:         baseURL,
		LLMAPIKey:          strings.TrimSpace(os.Getenv("LLM_API_KEY")),
		LLMModel:           model,
		LLMProxy:           strings.TrimSpace(os.Getenv("LLM_PROXY")),
		LLMFallbackBaseURL: fbBaseURL,
		LLMFallbackAPIKey:  fbAPIKey,
		LLMFallbackModel:   fbModel,
		DatabaseURL:        strings.TrimSpace(os.Getenv("DATABASE_URL")),
		DBPath:             dbPath,
		AdminUsername:      adminUser,
		AdminPassword:      adminPwd,
		RateLimitPerMin:    ratePerMin,
		RateLimitPerDay:    ratePerDay,
	}
}

func parseEnvInt(key string, defVal int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return defVal
	}
	return v
}

// IsLLMReady 检查大模型 API Key 是否已配置
func (c *Config) IsLLMReady() bool {
	return c.LLMAPIKey != ""
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
