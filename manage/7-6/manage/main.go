package main

import (
	"manage/models"
	"manage/router"
)

func main() {

	// 初始化gorm.db
	models.NewGormDB()
	r := router.App()
	r.Run(":8081")
}
