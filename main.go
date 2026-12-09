package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"family-menu/internal/db"
	"family-menu/internal/handler"
	"family-menu/internal/service"
	"family-menu/web"
)

func main() {
	addr := flag.String("addr", envOrDefault("ADDR", ":8080"), "HTTP 监听地址")
	dbPath := flag.String("db", envOrDefault("DB_PATH", "./data/family_menu.db"), "SQLite 数据库文件路径")
	flag.Parse()

	conn, err := db.Open(*dbPath)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer conn.Close()

	dishSvc := service.NewDishService(conn)
	memberSvc := service.NewMemberService(conn)
	recordSvc := service.NewMealRecordService(conn)
	menuSvc := service.NewMenuService(conn)

	mux := http.NewServeMux()
	h := handler.New(dishSvc, memberSvc, recordSvc, menuSvc)
	h.Register(mux)
	mux.Handle("/", web.StaticHandler())

	srv := &http.Server{
		Addr:              *addr,
		Handler:           withCORS(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("🍽️ 家庭饭桌决策系统 (Lite) 启动成功: http://0.0.0.0%s (DB: %s)", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
