package main

import (
	"bookstore/config"
	"bookstore/global"
	"bookstore/web/router"
	"fmt"
	"net/http"
	"os"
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
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println("服务器启动失败 ...")
		os.Exit(-1)
	}
}
