package main

import (
	"manage/models"
	"manage/router"
)

func main() {
	models.NewGormDB()

	r := router.App()
	r.Run(":8081")
}
