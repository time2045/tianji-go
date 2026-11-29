package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"fortune-master/internal/config"
	"fortune-master/internal/server"
	"fortune-master/internal/store"
	"fortune-master/web"
)

func main() {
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
	fmt.Println("  观星阁 · 五行算命大师 Web 服务已启动")
	fmt.Printf("  前台地址: http://localhost:%s\n", cfg.Port)
	fmt.Printf("  管理后台: http://localhost:%s/admin\n", cfg.Port)
	fmt.Printf("  存储引擎: %s\n", st.DriverLabel())
	if cfg.IsLLMReady() {
		fmt.Printf("  大模型状态: 已就绪 (%s @ %s)\n", cfg.LLMModel, cfg.LLMBaseURL)
	} else {
		fmt.Println("  大模型状态: 未配置 LLM_API_KEY（可先体验精准排盘，配置 .env 后开启 AI 精批）")
	}
	fmt.Println("================================================")

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
