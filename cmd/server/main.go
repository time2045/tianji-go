package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fortune-master/internal/config"
	"fortune-master/internal/server"
	"fortune-master/internal/store"
	"fortune-master/web"
)

// Version 编译时通过 -ldflags "-X main.Version=v1.0.0" 注入
var Version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Printf("tianji-go %s\n", Version)
		return
	}

	cfg := config.Load()

	st, err := store.Open(cfg.DatabaseURL, cfg.DBPath)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer st.Close()

	srv := server.New(cfg, st, web.FS)

	addr := ":" + cfg.Port
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Println("================================================")
	fmt.Printf("  观星阁 · 五行算命大师 Web 服务已启动 (%s)\n", Version)
	fmt.Printf("  前台地址: http://localhost:%s\n", cfg.Port)
	fmt.Printf("  管理后台: http://localhost:%s/admin\n", cfg.Port)
	fmt.Printf("  存储引擎: %s\n", st.DriverLabel())
	if cfg.IsLLMReady() {
		fmt.Printf("  主大模型: 已就绪 (%s @ %s)\n", cfg.LLMModel, cfg.LLMBaseURL)
		if cfg.LLMFallbackAPIKey != "" {
			fmt.Printf("  备用容灾: 已启用 (%s @ %s)\n", cfg.LLMFallbackModel, cfg.LLMFallbackBaseURL)
		}
	} else {
		fmt.Println("  大模型状态: 未配置 LLM_API_KEY（可先体验精准排盘，配置 .env 后开启 AI 精批）")
	}
	fmt.Println("================================================")

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	// 监听 SIGINT / SIGTERM 优雅停机（适配 Render 滚动发版，零丢日志、零截断进行中请求）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("收到退出信号 (%v)，正在优雅停机并刷盘异步日志...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	srv.Shutdown()
	log.Println("观星阁服务已安全退出。")
}
