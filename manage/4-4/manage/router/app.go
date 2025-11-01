package router

import (
	"manage/middleware"
	"manage/service"

	"github.com/gin-gonic/gin"
)

func App() *gin.Engine {
	r := gin.Default()

	// 添加跨域中间件
	r.Use(middleware.Cors())

	// 根据用户名和密码登录路由
	r.POST("/login/password", service.LoginPassword)

	// 管理列表
	r.GET("/user", service.GetUserList)
	// 更新管理员信息
	r.POST("/user", service.AddUser)
	// 更新管理员信息
	r.PUT("/user", service.UpdateUser)

	return r
}
