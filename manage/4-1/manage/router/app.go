package router

import (
	"manage/middleware"
	"manage/service"

	"github.com/gin-gonic/gin"
)

func App() *gin.Engine {
	r := gin.Default()

	r.Use(middleware.Cors())

	r.POST("/login/password", service.LoginPassword)

	r.GET("/user", service.GetUserList)

	return r
}
