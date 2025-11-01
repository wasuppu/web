package main

import (
	"bookstore/config"
	"bookstore/global"
)

func main() {
	config.InitConfig("conf/config.yaml")
	global.InitMySQL()
	global.InitRedis()
}
