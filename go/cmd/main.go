package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"mimo-proxy/internal/adapters"
	"mimo-proxy/internal/admin"
	"mimo-proxy/internal/config"
	"mimo-proxy/internal/db"
	"mimo-proxy/internal/middleware"
)

func main() {
	// 初始化数据库
	db.InitDb()

	// 加载配置
	config.LoadConfig()

	// 创建路由器
	r := mux.NewRouter()

	// CORS 中间件
	r.Use(middleware.CorsMiddleware)

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ok",
			"ts":     time.Now().Unix(),
		})
	}).Methods("GET")

	// 注册路由
	adapters.RegisterOpenAI(r)
	adapters.RegisterAnthropic(r)
	admin.RegisterAdmin(r)

	// 启动服务器
	addr := fmt.Sprintf(":%d", config.GetConfig().Port)
	log.Printf("MiMo Proxy running on http://localhost%s", addr)
	log.Printf("Admin UI: http://localhost%s/", addr)
	log.Printf("THINK_MODE: %s", config.GetConfig().ThinkMode)

	server := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
