package main

import (
	"bookstore/config"
	"bookstore/global"
	"bookstore/web/router"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	config.InitConfig("conf/config.yaml")
	global.InitMySQL()
	global.InitRedis()

	r := router.InitRouter()
	addr := fmt.Sprintf("%s:%d", "localhost", config.AppConfig.Server.Port)

	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 信号监听
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	// 在goroutine中启动服务器
	go func() {
		log.Printf("服务器运行地址: http://localhost%s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("运行服务器失败: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	sig := <-quit
	log.Printf("收到信号: %v", sig)

	switch sig {
	case syscall.SIGINT:
		log.Println("收到 SIGINT (Ctrl+C), 关闭服务器r...")
	case syscall.SIGTERM:
		log.Println("收到 SIGTERM, 关闭服务器...")
	case syscall.SIGHUP:
		log.Println("收到 SIGHUP, 关闭服务器...")
	case syscall.SIGQUIT:
		log.Println("收到 SIGQUIT, 关闭服务器...")
	default:
		log.Printf("收到信号 %v, 关闭服务器...", sig)
	}

	// 创建5秒超时的context用于优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 关闭HTTP服务器
	log.Println("关闭 HTTP 服务器中...")
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("服务器错误退出: %v", err)
	} else {
		log.Println("服务器正常退出")
	}

	// 清理资源
	log.Println("清理资源...")
	cleanupResources()

	// 等待一小段时间确保所有资源都被正确释放
	time.Sleep(100 * time.Millisecond)
	log.Println("服务器成功退出")

	// 强制退出程序
	os.Exit(0)
}

// cleanupResources 清理资源
func cleanupResources() {
	// 关闭数据库连接
	if global.DBClient != nil {
		log.Println("关闭数据库连接...")
		global.CloseDB()
	}

	// 关闭Redis连接
	if global.RedisClient != nil {
		log.Println("关闭 redis 连接...")
		global.CloseRedis()
	}

	// 等待一小段时间确保所有资源都被正确释放
	time.Sleep(100 * time.Millisecond)
	log.Println("所有资源清理完毕")
}
